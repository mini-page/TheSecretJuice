# Plan: Fix 404 Links & Embed Documentation Viewer

## Objective
Fix the broken "View Docs" links on the `index.html` page that lead to 404 errors, and implement a dynamic Markdown viewer so users can read module documentation directly within the website without leaving.

## Scope & Impact
- **Affected Files:** `docs/index.html`, `docs/module.html` (New File).
- **Impact:** Users will be able to click "View Docs" and see a beautifully rendered version of the Markdown documentation files (from `docs/modules/` and `docs/packs/`) seamlessly integrated into the website's UI.

## Proposed Solution
1. **Create `docs/module.html`:**
   - This new HTML file will act as a dynamic wrapper.
   - It will use JavaScript to read the `?name=` and `&type=` URL parameters.
   - It will fetch the corresponding `.md` file from the repository (`docs/modules/` or `docs/packs/`).
   - It will use the `marked.js` library via CDN to parse the raw Markdown into HTML.
   - It will inject the parsed HTML into a styled container that matches the site's dark, modern aesthetic.

2. **Fix Links in `docs/index.html`:**
   - Currently, some buttons in `index.html` link to `modules.html?type=pack` instead of specific packs. I will update these to point to the new `module.html` where appropriate.
   - Ensure the Visuals & Presets link targets the correct `theme-highcontext.md` file via the dynamic viewer.

## Alternatives Considered
- *Static HTML generation:* Converting every `.md` file to a `.html` file manually or via a build step. *Rejected* because it adds friction to the workflow; dynamic fetching allows the `.md` files to serve as both GitHub repository docs and website content seamlessly.

## Implementation Steps
1. Create `docs/module.html` with the fetch logic and Markdown parser.
2. Update `docs/index.html` to ensure all "View Docs" buttons point correctly to `module.html?name=<module_name>`.

## Verification
- Serve the `docs/` folder locally and click every "View Docs" link on the homepage.
- Verify that the Markdown renders correctly, including headers, code blocks, and lists.
- Verify that incorrect URLs show a graceful "Documentation Not Found" error state.