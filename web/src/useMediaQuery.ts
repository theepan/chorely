import { useEffect, useState } from "react";

/** Subscribe to a CSS media query and re-render on changes. */
export function useMediaQuery(query: string): boolean {
  const [matches, setMatches] = useState(() =>
    typeof window !== "undefined" ? window.matchMedia(query).matches : false,
  );

  useEffect(() => {
    const mql = window.matchMedia(query);
    const onChange = () => setMatches(mql.matches);
    onChange();
    mql.addEventListener("change", onChange);
    return () => mql.removeEventListener("change", onChange);
  }, [query]);

  return matches;
}

/**
 * Responsive flags replacing the prototype's fake-device `ui` object.
 * Breakpoint intents preserved from the prototype:
 *   narrow  < 760  (single-column layouts)
 *   mobile  <= 480 (compact paddings, short labels)
 *   tablet  760..1024 (the prototype's side-by-side variant)
 */
export interface UI {
  narrow: boolean;
  mobile: boolean;
  tablet: boolean;
}

export function useUI(): UI {
  const narrow = useMediaQuery("(max-width: 759px)");
  const mobile = useMediaQuery("(max-width: 480px)");
  const tablet = useMediaQuery("(min-width: 760px) and (max-width: 1024px)");
  return { narrow, mobile, tablet };
}
