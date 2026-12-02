// Shared rendering of the server's simplified document preview.
function renderTextPreview(target, result) {
  const caption = document.createElement("small");
  caption.textContent = result.Label || "";
  const paper = document.createElement("div");
  paper.className = "preview-paper";
  for (const paragraph of result.Paragraphs || []) {
    const line = document.createElement(paragraph.Style === "title" ? "h3" : paragraph.Style === "heading" ? "h4" : "p");
    line.textContent = paragraph.Text;
    paper.append(line);
  }
  target.replaceChildren(caption, paper);
}
