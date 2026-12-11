(function () {
  "use strict";

  // Prevent Safari pinch gestures. The viewport meta and touch-action CSS cover
  // the other mobile browsers; this is the iOS Safari fallback.
  function blockGesture(event) {
    event.preventDefault();
  }
  document.addEventListener("gesturestart", blockGesture, { passive: false });
  document.addEventListener("gesturechange", blockGesture, { passive: false });
  document.addEventListener("gestureend", blockGesture, { passive: false });
})();
