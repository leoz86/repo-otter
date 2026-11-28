import DOMPurify from "dompurify";
import { marked } from "marked";

marked.setOptions({ gfm: true, breaks: false });

/** renderMarkdown turns the Markdown of a README into HTML the page can
 *  show. The HTML is cleaned, because a README is a file the app did not
 *  write. */
export function renderMarkdown(markdown: string): string {
  if (!markdown) return "";
  const html = marked.parse(markdown, { async: false });
  return DOMPurify.sanitize(html, { USE_PROFILES: { html: true } });
}
