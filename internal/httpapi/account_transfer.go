package httpapi

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"jotxt/internal/store"
	"jotxt/internal/version"
)

const (
	notesArchiveFormat    = "jotxt.notes"
	notesArchiveVersion   = 1
	notesArchiveMaxUpload = 64 << 20
	notesArchiveMaxNote   = 2 << 20
	notesArchiveMaxTotal  = 512 << 20
	notesArchiveMaxNotes  = 5000
	notesArchiveMaxBlocks = 5000
	notesArchiveMaxText   = 200_000
	notesArchiveMaxProps  = 256 << 10
	notesArchiveMaxAttach = 32 << 20
)

// notesArchive is the lossless manifest inside a portable ZIP export. The
// Markdown files are the interchange format; this manifest lets JOTXT restore
// every block, cover, and attachment on another installation.
type notesArchive struct {
	Format     string              `json:"format"`
	Version    int                 `json:"version"`
	ExportedAt time.Time           `json:"exportedAt,omitempty"`
	AppVersion string              `json:"appVersion,omitempty"`
	Notes      []notesArchiveEntry `json:"notes"`
}

type notesArchiveEntry struct {
	Path      string              `json:"path,omitempty"`
	Title     string              `json:"title"`
	Folder    string              `json:"folder,omitempty"`
	Icon      string              `json:"icon,omitempty"`
	Cover     string              `json:"cover,omitempty"`
	Tags      []string            `json:"tags,omitempty"`
	CreatedAt time.Time           `json:"createdAt,omitempty"`
	UpdatedAt time.Time           `json:"updatedAt,omitempty"`
	Blocks    []notesArchiveBlock `json:"blocks"`
}

type notesArchiveBlock struct {
	Type    string         `json:"type"`
	Text    string         `json:"text"`
	Checked bool           `json:"checked,omitempty"`
	Props   map[string]any `json:"props,omitempty"`
}

var (
	mediaURLPattern       = regexp.MustCompile(`/media/[A-Za-z0-9_-]+/[A-Za-z0-9._-]+`)
	portableAttachPattern = regexp.MustCompile(`attachments/[A-Za-z0-9._-]+`)
	markdownLinkPattern   = regexp.MustCompile(`(!?\[[^\]]*\]\()\s*([^)\s]+)((?:\s+"[^"]*")?\s*\))`)
	notesBlockTypeSet     = map[string]bool{
		"text": true, "heading1": true, "heading2": true, "heading3": true,
		"bullet": true, "numbered": true, "todo": true, "quote": true,
		"callout": true, "code": true, "divider": true, "webclip": true,
		"image": true, "video": true, "table": true,
	}
	errNoNotes            = errors.New("no notes found in archive")
	errUnsupportedMedia   = errors.New("unsupported media")
	errImportFileTooLarge = errors.New("file too large")
)

type notesAttachment struct {
	portable string
	source   string
}

type notesImportResult struct {
	Notes       int `json:"notes"`
	Folders     int `json:"folders"`
	Attachments int `json:"attachments"`
	Skipped     int `json:"skipped"`
}

// exportAccountNotes streams every non-template, non-trashed note owned by the
// signed-in user as a ZIP of Markdown files plus a JOTXT manifest.
func (a *API) exportAccountNotes(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	file, name, result, err := a.buildNotesArchive(u)
	if err != nil {
		a.internal(w, err)
		return
	}
	defer os.Remove(file.Name())
	defer file.Close()
	a.audit(r, u, "account.export", u.Username,
		fmt.Sprintf("%d notes, %d attachments", result.Notes, result.Attachments))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, name, time.Now(), file)
}

func (a *API) buildNotesArchive(u *store.User) (*os.File, string, notesImportResult, error) {
	var result notesImportResult
	pages, err := a.Store.ListPages(u.ID, false, false)
	if err != nil {
		return nil, "", result, err
	}
	folders, _ := a.Store.ListFolders(u.ID)
	folderNames := make(map[string]string, len(folders))
	for _, folder := range folders {
		folderNames[folder.ID] = folder.Name
	}

	details := make([]*store.PageDetail, 0, len(pages))
	for _, p := range pages {
		detail, err := a.Store.GetPage(u.ID, p.ID)
		if errors.Is(err, store.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, "", result, err
		}
		details = append(details, detail)
	}

	mediaURLs := map[string]bool{}
	for _, detail := range details {
		collectMediaURLs(detail.Cover, mediaURLs)
		for _, block := range detail.Blocks {
			collectMediaURLs(block.Text, mediaURLs)
			collectPropsMedia(block.Props, mediaURLs)
		}
	}

	usedAttachments := map[string]bool{}
	urlToPortable := map[string]string{}
	attachments := make([]notesAttachment, 0, len(mediaURLs))
	mediaPrefix := "/media/" + u.ID + "/"
	urls := make([]string, 0, len(mediaURLs))
	for url := range mediaURLs {
		urls = append(urls, url)
	}
	sort.Strings(urls)
	for _, mediaURL := range urls {
		if !strings.HasPrefix(mediaURL, mediaPrefix) {
			continue
		}
		base := path.Base(mediaURL)
		if base == "." || base == "/" || strings.Contains(base, "..") {
			continue
		}
		source := filepath.Join(a.FilesDir, u.ID, base)
		info, err := os.Stat(source)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		ext := strings.ToLower(path.Ext(base))
		stem := strings.TrimSuffix(base, path.Ext(base))
		name := uniqueArchiveName(safeAttachmentName(stem)+ext, usedAttachments)
		portable := "attachments/" + name
		urlToPortable[mediaURL] = portable
		attachments = append(attachments, notesAttachment{portable: portable, source: source})
	}
	sort.Slice(attachments, func(i, j int) bool { return attachments[i].portable < attachments[j].portable })

	tmp, err := os.CreateTemp("", "jotxt-notes-*.zip")
	if err != nil {
		return nil, "", result, err
	}
	cleanup := func() {
		tmp.Close()
		os.Remove(tmp.Name())
	}
	zw := zip.NewWriter(tmp)
	writeEntry := func(name string, data []byte) error {
		entry, err := zw.Create(name)
		if err != nil {
			return err
		}
		_, err = entry.Write(data)
		return err
	}

	readme := "JOTXT notes export\n" +
		"===================\n\n" +
		"Every note is stored as a Markdown file under notes/. Attachments are in\n" +
		"attachments/ and are linked with relative paths, so the folder can be opened\n" +
		"directly in Obsidian, Joplin, or another Markdown editor.\n\n" +
		"manifest.json contains the complete JOTXT block structure. Import this ZIP in\n" +
		"JOTXT account settings to restore the notes without losing any formatting.\n"
	if err := writeEntry("README.txt", []byte(readme)); err != nil {
		cleanup()
		return nil, "", result, err
	}

	usedNotes := map[string]bool{}
	usedFolders := map[string]bool{}
	folderPaths := map[string]string{}
	for _, folder := range folders {
		folderPaths[folder.ID] = uniqueArchiveName(safePathName(folder.Name), usedFolders)
	}
	archiveDoc := notesArchive{
		Format:     notesArchiveFormat,
		Version:    notesArchiveVersion,
		ExportedAt: time.Now().UTC(),
		AppVersion: version.Version,
		Notes:      make([]notesArchiveEntry, 0, len(details)),
	}

	for _, detail := range details {
		dir := "notes"
		folderName := folderNames[detail.FolderID]
		if pathName := folderPaths[detail.FolderID]; pathName != "" {
			dir += "/" + pathName
		}
		notePath := uniqueNotePath(dir, detail.Title, usedNotes)

		entry := notesArchiveEntry{
			Path:      notePath,
			Title:     detail.Title,
			Folder:    folderName,
			Icon:      detail.Icon,
			CreatedAt: detail.CreatedAt,
			UpdatedAt: detail.UpdatedAt,
			Tags:      detail.Tags,
			Blocks:    make([]notesArchiveBlock, 0, len(detail.Blocks)),
		}
		entry.Cover = portableCover(detail.Cover, urlToPortable)
		for _, block := range detail.Blocks {
			entry.Blocks = append(entry.Blocks, notesArchiveBlock{
				Type:    block.Type,
				Text:    rewriteMediaURLs(block.Text, urlToPortable),
				Checked: block.Checked,
				Props:   rewritePropsMedia(block.Props, urlToPortable),
			})
		}
		archiveDoc.Notes = append(archiveDoc.Notes, entry)

		relativeMap := make(map[string]string, len(urlToPortable))
		depth := strings.Count(path.Dir(notePath), "/") + 1
		prefix := strings.Repeat("../", depth)
		for mediaURL, portable := range urlToPortable {
			relativeMap[mediaURL] = prefix + portable
		}
		body := store.RenderMarkdown(detail)
		body = rewriteMediaURLs(body, relativeMap)
		markdownCover := relativeMap[detail.Cover]
		if markdownCover == "" && strings.HasPrefix(detail.Cover, "/assets/") {
			markdownCover = detail.Cover
		}
		front := notesFrontMatter(entry, markdownCover)
		if err := writeEntry(notePath, []byte(front+body)); err != nil {
			cleanup()
			return nil, "", result, err
		}
	}

	manifest, err := json.MarshalIndent(archiveDoc, "", "  ")
	if err != nil {
		cleanup()
		return nil, "", result, err
	}
	if err := writeEntry("manifest.json", append(manifest, '\n')); err != nil {
		cleanup()
		return nil, "", result, err
	}

	for _, attachment := range attachments {
		info, err := os.Stat(attachment.source)
		if err != nil {
			continue
		}
		header := &zip.FileHeader{Name: attachment.portable, Method: zip.Store, Modified: info.ModTime()}
		header.SetMode(info.Mode())
		out, err := zw.CreateHeader(header)
		if err != nil {
			cleanup()
			return nil, "", result, err
		}
		in, err := os.Open(attachment.source)
		if err != nil {
			cleanup()
			return nil, "", result, err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := in.Close()
		if copyErr != nil {
			cleanup()
			return nil, "", result, copyErr
		}
		if closeErr != nil {
			cleanup()
			return nil, "", result, closeErr
		}
		result.Attachments++
	}
	result.Notes = len(archiveDoc.Notes)

	if err := zw.Close(); err != nil {
		cleanup()
		return nil, "", result, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		cleanup()
		return nil, "", result, err
	}
	name := "jotxt-notes-" + time.Now().UTC().Format("20060102-150405") + ".zip"
	return tmp, name, result, nil
}

func notesFrontMatter(entry notesArchiveEntry, cover string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("title: " + yamlQuote(entry.Title) + "\n")
	if entry.Icon != "" {
		b.WriteString("icon: " + yamlQuote(entry.Icon) + "\n")
	}
	if len(entry.Tags) > 0 {
		quoted := make([]string, 0, len(entry.Tags))
		for _, tag := range entry.Tags {
			quoted = append(quoted, yamlQuote(tag))
		}
		b.WriteString("tags: [" + strings.Join(quoted, ", ") + "]\n")
	}
	if entry.Folder != "" {
		b.WriteString("jotxt_folder: " + yamlQuote(entry.Folder) + "\n")
	}
	if cover != "" {
		b.WriteString("jotxt_cover: " + yamlQuote(cover) + "\n")
	}
	if !entry.CreatedAt.IsZero() {
		b.WriteString("created: " + yamlQuote(entry.CreatedAt.UTC().Format(time.RFC3339)) + "\n")
	}
	if !entry.UpdatedAt.IsZero() {
		b.WriteString("updated: " + yamlQuote(entry.UpdatedAt.UTC().Format(time.RFC3339)) + "\n")
	}
	b.WriteString("---\n\n")
	return b.String()
}

func yamlQuote(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		`"`, `\"`,
		"\n", `\n`,
		"\r", `\r`,
		"\t", `\t`,
	)
	return `"` + replacer.Replace(value) + `"`
}

func portableCover(cover string, media map[string]string) string {
	cover = strings.TrimSpace(cover)
	if cover == "" {
		return ""
	}
	if mapped, ok := media[cover]; ok {
		return mapped
	}
	if strings.HasPrefix(cover, "/assets/") {
		return cover
	}
	return ""
}

func collectMediaURLs(value string, out map[string]bool) {
	for _, match := range mediaURLPattern.FindAllString(value, -1) {
		out[match] = true
	}
}

func collectPropsMedia(props map[string]any, out map[string]bool) {
	for _, value := range props {
		switch typed := value.(type) {
		case string:
			collectMediaURLs(typed, out)
		case []any:
			for _, item := range typed {
				if text, ok := item.(string); ok {
					collectMediaURLs(text, out)
				} else if nested, ok := item.(map[string]any); ok {
					collectPropsMedia(nested, out)
				}
			}
		case map[string]any:
			collectPropsMedia(typed, out)
		}
	}
}

func rewriteMediaURLs(value string, media map[string]string) string {
	if value == "" || len(media) == 0 {
		return value
	}
	return mediaURLPattern.ReplaceAllStringFunc(value, func(url string) string {
		if replacement, ok := media[url]; ok {
			return replacement
		}
		return url
	})
}

func rewritePropsMedia(props map[string]any, media map[string]string) map[string]any {
	if props == nil {
		return nil
	}
	out := make(map[string]any, len(props))
	for key, value := range props {
		out[key] = rewriteMediaValue(value, media)
	}
	return out
}

func rewriteMediaValue(value any, media map[string]string) any {
	switch typed := value.(type) {
	case string:
		return rewriteMediaURLs(typed, media)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = rewriteMediaValue(item, media)
		}
		return out
	case map[string]any:
		return rewritePropsMedia(typed, media)
	default:
		return value
	}
}

func safeAttachmentName(value string) string {
	return safeArchiveName(value, false)
}

func safePathName(value string) string {
	return safeArchiveName(value, true)
}

func safeArchiveName(value string, keepSpaces bool) string {
	value = strings.TrimSpace(value)
	var b strings.Builder
	for _, r := range value {
		switch {
		case r < 32 || r == 127:
			continue
		case strings.ContainsRune(`/\:*?"<>|`, r), !keepSpaces && r == ' ':
			b.WriteRune('-')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), " .-")
	if out == "" {
		out = "file"
	}
	runes := []rune(out)
	if len(runes) > 80 {
		out = string(runes[:80])
	}
	return out
}

func uniqueArchiveName(name string, used map[string]bool) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "file"
	}
	ext := path.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	candidate := name
	for i := 2; used[strings.ToLower(candidate)]; i++ {
		candidate = fmt.Sprintf("%s-%d%s", stem, i, ext)
	}
	used[strings.ToLower(candidate)] = true
	return candidate
}

func uniqueNotePath(dir, title string, used map[string]bool) string {
	name := safePathName(title)
	if name == "" {
		name = "Untitled"
	}
	for i := 1; ; i++ {
		candidate := name
		if i > 1 {
			candidate = fmt.Sprintf("%s (%d)", name, i)
		}
		rel := dir + "/" + candidate + ".md"
		key := strings.ToLower(rel)
		if !used[key] {
			used[key] = true
			return rel
		}
	}
}
