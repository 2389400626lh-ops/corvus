/** How scrolls started from code should move. CSS (index.css) already stops animations and
 *  transitions when the system asks for reduced motion, but cannot reach `behavior: "smooth"`
 *  passed to scrollIntoView or scrollTo, so those calls ask here: "auto" (a jump) with reduce,
 *  "smooth" otherwise, and also when there is no window or matchMedia to ask (tests under node). */
export function scrollBehavior(): ScrollBehavior {
  try {
    return window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth";
  } catch { return "smooth"; }
}
