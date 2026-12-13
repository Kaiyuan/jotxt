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
	"sort"
	"strings"

	"jotxt/internal/secure"
	"jotxt/internal/store"
)

var (
	errInvalidArchive = errors.New("invalid notes archive")
	errTooManyNotes   = errors.New("too many notes")
)

const notesArchiveMaxEntries = 20000

type zipIndex struct {
	root     string
	files    map[string]*zip.File
	manifest *notesArchive
	budget   int64
}

func (a *API) importAccountNotes(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	r.Body = http.MaxBytesReader(w, r.Body, notesArchiveMaxUpload+(4<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			a.fail(w, http.StatusRequestEntityTooLarge, "Archive is too large (maximum 64 MB)")
			return
		}
		a.fail(w, http.StatusBadRequest, "Upload a ZIP archive or a Markdown file")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		a.fail(w, http.StatusBadRequest, "A ZIP archive or Markdown file is required")
		return
	}
	defer file.Close()

	name := filepath.Base(header.Filename)
	ext := strings.ToLower(filepath.Ext(name))
	var result notesImportResult
	switch ext {
	case ".zip":
		result, err = a.importNotesZip(u, file)
	case ".md", ".markdown", ".mdown", ".txt":
		result, err = a.importNotesMarkdownFile(u, name, file)
	default:
		if isZipReader(file) {
			result, err = a.importNotesZip(u, file)
		} else {
			result, err = a.importNotesMarkdownFile(u, name, file)
		}
	}
	if err != nil {
		switch {
		case errors.Is(err, errNoNotes):
			a.fail(w, http.StatusBadRequest, "No Markdown notes were found in this archive")
		case errors.Is(err, errTooManyNotes):
			a.fail(w, http.StatusBadRequest, "This archive contains too many notes (maximum 5000)")
		case errors.Is(err, errImportFileTooLarge):
			a.fail(w, http.StatusRequestEntityTooLarge, "This file is too large to import")
		case errors.Is(err, errInvalidArchive):
			a.fail(w, http.StatusBadRequest, "That file is not a valid JOTXT notes archive or ZIP file")
		default:
			a.internal(w, err)
		}
		return
	}

	a.audit(r, u, "account.import", u.Username,
		fmt.Sprintf("%d notes, %d folders, %d attachments", result.Notes, result.Folders, result.Attachments))
	a.notify(r, u.ID, map[string]any{"type": "lists"})
	a.json(w, http.StatusCreated, map[string]any{
		"ok":          true,
		"imported":    result.Notes,
		"notes":       result.Notes,
		"folders":     result.Folders,
		"attachments": result.Attachments,
		"skipped":     result.Skipped,
	})
}

func isZipReader(file io.ReadSeeker) bool {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false
	}
	head := make([]byte, 4)
	n, _ := io.ReadFull(file, head)
	_, _ = file.Seek(0, io.SeekStart)
	return n == 4 && head[0] == 'P' && head[1] == 'K'
}

func (a *API) importNotesZip(u *store.User, file io.ReadSeeker) (notesImportResult, error) {
	size, err := file.Seek(0, io.SeekEnd)
	if err != nil {
		return notesImportResult{}, err
	}
	if size <= 0 {
		return notesImportResult{}, errInvalidArchive
	}
	if size > notesArchiveMaxUpload {
		return notesImportResult{}, errImportFileTooLarge
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return notesImportResult{}, err
	}
	readerAt, ok := file.(io.ReaderAt)
	if !ok {
		return notesImportResult{}, errInvalidArchive
	}
	zr, err := zip.NewReader(readerAt, size)
	if err != nil {
		return notesImportResult{}, errInvalidArchive
	}
	var total uint64
	entries := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		entries++
		if f.UncompressedSize64 > notesArchiveMaxTotal-total {
			return notesImportResult{}, errImportFileTooLarge
		}
		total += f.UncompressedSize64
		if entries > notesArchiveMaxEntries {
			return notesImportResult{}, errImportFileTooLarge
		}
	}
	index := newZipIndex(zr)
	if index.manifest != nil {
		return a.importNotesManifest(u, index, *index.manifest)
	}
	return a.importMarkdownArchive(u, index)
}

func (a *API) importNotesMarkdownFile(u *store.User, name string, file io.Reader) (notesImportResult, error) {
	data, err := readLimited(file, notesArchiveMaxNote)
	if err != nil {
		return notesImportResult{}, err
	}
	rel := filepath.Base(name)
	doc := parseMarkdownDocument(rel, data)
	imp := newNotesImporter(a, u, nil)
	cover := imp.resolveGenericCover(doc.Cover, rel)
	entry := notesArchiveEntry{
		Title:  doc.Title,
		Folder: doc.Folder,
		Icon:   doc.Icon,
		Cover:  cover,
		Tags:   doc.Tags,
	}
	if err := imp.createPage(entry, markdownBlocks(doc.Body)); err != nil {
		return imp.result(), err
	}
	return imp.result(), nil
}

func (a *API) importNotesManifest(u *store.User, index *zipIndex, doc notesArchive) (notesImportResult, error) {
	imp := newNotesImporter(a, u, index)
	if doc.Version != notesArchiveVersion {
		return notesImportResult{}, fmt.Errorf("%w: unsupported manifest version %d", errInvalidArchive, doc.Version)
	}
	if len(doc.Notes) == 0 {
		return notesImportResult{}, errNoNotes
	}
	if len(doc.Notes) > notesArchiveMaxNotes {
		return notesImportResult{}, errTooManyNotes
	}
	imp.uploadManifestAttachments()
	for _, raw := range doc.Notes {
		folder := strings.TrimSpace(raw.Folder)
		if folder == "" && raw.Path != "" {
			folder = archiveFolder(strings.TrimPrefix(raw.Path, "notes/"))
		}
		entry := notesArchiveEntry{
			Title: raw.Title, Folder: folder, Icon: raw.Icon,
			Cover: raw.Cover, Tags: raw.Tags,
		}
		if entry.Title == "" && raw.Path != "" {
			entry.Title = filenameTitle(raw.Path)
		}
		if err := imp.createPage(entry, manifestBlocks(raw.Blocks)); err != nil {
			return imp.result(), err
		}
	}
	if imp.notes == 0 {
		return imp.result(), errNoNotes
	}
	return imp.result(), nil
}

func (a *API) importMarkdownArchive(u *store.User, index *zipIndex) (notesImportResult, error) {
	entries := index.markdownEntries()
	if len(entries) == 0 {
		return notesImportResult{}, errNoNotes
	}
	if len(entries) > notesArchiveMaxNotes {
		return notesImportResult{}, errTooManyNotes
	}
	imp := newNotesImporter(a, u, index)
	for _, file := range entries {
		if imp.notes >= notesArchiveMaxNotes {
			imp.skipped++
			continue
		}
		rel := index.relativeName(file)
		data, err := index.read(file, notesArchiveMaxNote)
		if err != nil {
			imp.skipped++
			continue
		}
		doc := parseMarkdownDocument(rel, data)
		body := imp.resolveMarkdownMedia(doc.Body, rel)
		cover := imp.resolveGenericCover(doc.Cover, rel)
		entry := notesArchiveEntry{
			Title: doc.Title, Folder: doc.Folder, Icon: doc.Icon,
			Cover: cover, Tags: doc.Tags,
		}
		if err := imp.createPage(entry, markdownBlocks(body)); err != nil {
			return imp.result(), err
		}
	}
	if imp.notes == 0 {
		return imp.result(), errNoNotes
	}
	return imp.result(), nil
}

type notesImporter struct {
	api         *API
	user        *store.User
	index       *zipIndex
	folders     map[string]string
	notes       int
	folderNew   int
	attachments int
	skipped     int
	mediaCache  map[string]string
}

func newNotesImporter(a *API, u *store.User, index *zipIndex) *notesImporter {
	imp := &notesImporter{
		api: a, user: u, index: index,
		folders:    map[string]string{},
		mediaCache: map[string]string{},
	}
	if folders, err := a.Store.ListFolders(u.ID); err == nil {
		for _, folder := range folders {
			imp.folders[strings.ToLower(folder.Name)] = folder.ID
		}
	}
	return imp
}

func (imp *notesImporter) result() notesImportResult {
	return notesImportResult{
		Notes: imp.notes, Folders: imp.folderNew,
		Attachments: imp.attachments, Skipped: imp.skipped,
	}
}

func (imp *notesImporter) folderFor(name string) (string, error) {
	name = clipFolderName(name)
	if name == "" {
		return "", nil
	}
	key := strings.ToLower(name)
	if id, ok := imp.folders[key]; ok {
		return id, nil
	}
	if len(imp.folders) >= 200 {
		return "", nil
	}
	folder, err := imp.api.Store.CreateFolder(imp.user.ID, name)
	if errors.Is(err, store.ErrForbidden) {
		// The account reached its folder limit; keep the note unfiled.
		return "", nil
	}
	if err != nil {
		return "", err
	}
	imp.folders[key] = folder.ID
	imp.folderNew++
	return folder.ID, nil
}

// clipFolderName matches the store's 80-byte folder limit without splitting a
// multi-byte rune, so non-Latin folder names import instead of failing.
func clipFolderName(name string) string {
	name = strings.TrimSpace(name)
	if len(name) <= 80 {
		return name
	}
	cut := 0
	for index := range name {
		if index > 80 {
			break
		}
		cut = index
	}
	return strings.TrimSpace(name[:cut])
}

func (imp *notesImporter) createPage(entry notesArchiveEntry, blocks []store.Block) error {
	title := strings.TrimSpace(entry.Title)
	if title == "" {
		title = "Untitled"
	}
	icon := entry.Icon
	if icon == "" {
		icon = "◻"
	}
	cover := imp.resolveCover(entry.Cover)
	for i := range blocks {
		blocks[i].Text = imp.rewriteImportedString(blocks[i].Text)
		blocks[i].Props = rewritePropsWith(blocks[i].Props, imp.rewriteImportedString)
	}
	folderID, err := imp.folderFor(entry.Folder)
	if err != nil {
		return err
	}
	page, err := imp.api.Store.CreatePageInFolder(imp.user.ID, title, icon, cover, entry.Tags, folderID)
	if err != nil {
		return err
	}
	if err := imp.api.Store.SaveBlocks(imp.user.ID, page.ID, blocks); err != nil {
		return err
	}
	imp.notes++
	return nil
}

func (imp *notesImporter) rewriteImportedString(value string) string {
	if value == "" {
		return value
	}
	value = portableAttachPattern.ReplaceAllStringFunc(value, func(ref string) string {
		if url, ok := imp.mediaCache[ref]; ok && url != "" {
			return url
		}
		return ref
	})
	prefix := "/media/" + imp.user.ID + "/"
	return mediaURLPattern.ReplaceAllStringFunc(value, func(url string) string {
		if strings.HasPrefix(url, prefix) {
			return url
		}
		return ""
	})
}

func (imp *notesImporter) resolveCover(cover string) string {
	cover = strings.TrimSpace(cover)
	if cover == "" {
		return ""
	}
	resolved := imp.rewriteImportedString(cover)
	if strings.HasPrefix(resolved, "/media/"+imp.user.ID+"/") || strings.HasPrefix(resolved, "/assets/") {
		return resolved
	}
	return ""
}

func (imp *notesImporter) resolveGenericCover(cover, rel string) string {
	cover = strings.TrimSpace(cover)
	if cover == "" {
		return ""
	}
	if strings.HasPrefix(cover, "/assets/") {
		return cover
	}
	if !relativeMediaTarget(cover) {
		return ""
	}
	target := cleanLinkTarget(cover)
	archivePath := path.Join(path.Dir(rel), target)
	url, err := imp.uploadArchivePath(archivePath)
	if err != nil || url == "" {
		return ""
	}
	return url
}

func (imp *notesImporter) resolveMarkdownMedia(body, rel string) string {
	if imp.index == nil || body == "" {
		return body
	}
	return rewriteMarkdownLinks(body, func(target string) string {
		if !relativeMediaTarget(target) {
			return target
		}
		archivePath := path.Join(path.Dir(rel), cleanLinkTarget(target))
		url, err := imp.uploadArchivePath(archivePath)
		if err != nil || url == "" {
			return target
		}
		return url
	})
}

func (imp *notesImporter) uploadManifestAttachments() {
	if imp.index == nil {
		return
	}
	names := imp.index.attachmentEntries()
	for _, rel := range names {
		if imp.attachments >= notesArchiveMaxEntries {
			break
		}
		url, err := imp.uploadArchivePath(rel)
		if err != nil {
			imp.skipped++
			continue
		}
		if url != "" {
			imp.mediaCache[rel] = url
		}
	}
}

func (imp *notesImporter) uploadArchivePath(rel string) (string, error) {
	if imp.index == nil {
		return "", nil
	}
	if cached, ok := imp.mediaCache[rel]; ok {
		return cached, nil
	}
	file := imp.index.lookup(rel)
	if file == nil {
		imp.mediaCache[rel] = ""
		return "", nil
	}
	data, err := imp.index.read(file, notesArchiveMaxAttach)
	if err != nil {
		imp.mediaCache[rel] = ""
		return "", err
	}
	url, err := imp.api.saveUserMedia(imp.user.ID, data)
	if err != nil {
		imp.mediaCache[rel] = ""
		return "", err
	}
	imp.mediaCache[rel] = url
	imp.attachments++
	return url, nil
}

func (a *API) saveUserMedia(userID string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errUnsupportedMedia
	}
	contentType := http.DetectContentType(data)
	ext, ok := allowedMediaTypes[contentType]
	if !ok {
		return "", errUnsupportedMedia
	}
	dir := filepath.Join(a.FilesDir, userID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	token, err := secure.RandomToken(16)
	if err != nil {
		return "", err
	}
	name := token + ext
	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return "", err
	}
	if _, err := dst.Write(data); err != nil {
		dst.Close()
		_ = os.Remove(dst.Name())
		return "", err
	}
	if err := dst.Close(); err != nil {
		_ = os.Remove(dst.Name())
		return "", err
	}
	return "/media/" + userID + "/" + name, nil
}

func manifestBlocks(raw []notesArchiveBlock) []store.Block {
	if len(raw) > notesArchiveMaxBlocks {
		raw = raw[:notesArchiveMaxBlocks]
	}
	blocks := make([]store.Block, 0, len(raw))
	for _, item := range raw {
		typ := strings.ToLower(strings.TrimSpace(item.Type))
		if typ == "" {
			typ = "text"
		}
		if !notesBlockTypeSet[typ] {
			typ = "text"
		}
		text := item.Text
		runes := []rune(text)
		if len(runes) > notesArchiveMaxText {
			text = string(runes[:notesArchiveMaxText])
		}
		props := item.Props
		if props == nil {
			props = map[string]any{}
		}
		if encoded, err := json.Marshal(props); err != nil || len(encoded) > notesArchiveMaxProps {
			props = map[string]any{}
		}
		blocks = append(blocks, store.Block{
			Type: typ, Text: text, Checked: item.Checked, Props: props,
		})
	}
	return blocks
}

func rewritePropsWith(props map[string]any, fn func(string) string) map[string]any {
	if props == nil {
		return nil
	}
	out := make(map[string]any, len(props))
	for key, value := range props {
		out[key] = rewriteValueWith(value, fn)
	}
	return out
}

func rewriteValueWith(value any, fn func(string) string) any {
	switch typed := value.(type) {
	case string:
		return fn(typed)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = rewriteValueWith(item, fn)
		}
		return out
	case map[string]any:
		return rewritePropsWith(typed, fn)
	default:
		return value
	}
}

func newZipIndex(zr *zip.Reader) *zipIndex {
	index := &zipIndex{files: map[string]*zip.File{}, budget: notesArchiveMaxTotal}
	var markdown []string
	var manifests []string
	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}
		name, ok := cleanZipName(file.Name)
		if !ok || skipZipPath(name) {
			continue
		}
		index.files[name] = file
		if isMarkdownName(name) {
			markdown = append(markdown, name)
		}
		if strings.EqualFold(path.Base(name), "manifest.json") {
			manifests = append(manifests, name)
		}
	}
	sort.Strings(markdown)
	sort.Slice(manifests, func(i, j int) bool {
		return strings.Count(manifests[i], "/") < strings.Count(manifests[j], "/")
	})
	for _, name := range manifests {
		data, err := index.read(index.files[name], 16<<20)
		if err != nil {
			continue
		}
		var doc notesArchive
		if err := json.Unmarshal(data, &doc); err != nil || doc.Format != notesArchiveFormat {
			continue
		}
		index.manifest = &doc
		dir := path.Dir(name)
		if dir == "." {
			index.root = ""
		} else {
			index.root = dir + "/"
		}
		return index
	}
	index.root = commonArchiveRoot(markdown)
	return index
}

func (index *zipIndex) relativeName(file *zip.File) string {
	name, ok := cleanZipName(file.Name)
	if !ok {
		return file.Name
	}
	if index.root != "" && strings.HasPrefix(name, index.root) {
		return strings.TrimPrefix(name, index.root)
	}
	return name
}

func (index *zipIndex) lookup(rel string) *zip.File {
	rel, ok := cleanZipName(rel)
	if !ok {
		return nil
	}
	if index.root != "" {
		if file := index.files[index.root+rel]; file != nil {
			return file
		}
	}
	return index.files[rel]
}

func (index *zipIndex) read(file *zip.File, max int64) ([]byte, error) {
	if index.budget <= 0 {
		return nil, errImportFileTooLarge
	}
	if max > index.budget {
		max = index.budget
	}
	data, err := readZipFile(file, max)
	if err != nil {
		// Count the attempted read so a liar header cannot force many large
		// failed reads across the archive.
		index.budget -= max
		return nil, err
	}
	index.budget -= int64(len(data))
	return data, nil
}

func (index *zipIndex) markdownEntries() []*zip.File {
	names := make([]string, 0)
	for name := range index.files {
		rel := name
		if index.root != "" && strings.HasPrefix(name, index.root) {
			rel = strings.TrimPrefix(name, index.root)
		}
		if isMarkdownName(rel) && !skipZipPath(rel) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	out := make([]*zip.File, 0, len(names))
	for _, name := range names {
		out = append(out, index.files[name])
	}
	return out
}

func (index *zipIndex) attachmentEntries() []string {
	names := make([]string, 0)
	for name := range index.files {
		rel := index.relativeName(index.files[name])
		if strings.HasPrefix(rel, "attachments/") {
			names = append(names, rel)
		}
	}
	sort.Strings(names)
	return names
}

func commonArchiveRoot(names []string) string {
	if len(names) == 0 {
		return ""
	}
	root := ""
	for i, name := range names {
		parts := strings.Split(name, "/")
		if len(parts) < 2 {
			return ""
		}
		if i == 0 {
			root = parts[0]
		} else if parts[0] != root {
			return ""
		}
	}
	if root == "" {
		return ""
	}
	return root + "/"
}

func cleanZipName(name string) (string, bool) {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Clean(name)
	name = strings.TrimPrefix(name, "/")
	if name == "" || name == "." || name == ".." || strings.HasPrefix(name, "../") {
		return "", false
	}
	return name, true
}

func skipZipPath(name string) bool {
	for _, part := range strings.Split(name, "/") {
		if part == "__MACOSX" || part == ".DS_Store" || strings.HasPrefix(part, "._") {
			return true
		}
	}
	return false
}

func isMarkdownName(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".md", ".markdown", ".mdown":
		return true
	default:
		return false
	}
}

func readLimited(reader io.Reader, max int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, errImportFileTooLarge
	}
	return data, nil
}

func readZipFile(file *zip.File, max int64) ([]byte, error) {
	if file == nil {
		return nil, errInvalidArchive
	}
	if file.UncompressedSize64 > uint64(max) {
		return nil, errImportFileTooLarge
	}
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return readLimited(reader, max)
}
