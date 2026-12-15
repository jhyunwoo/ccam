/** @type {import("vinext").NextConfig} */
export default {
  output: "export",
  // Only makes the export write <path>/index.html. The addresses have no
  // trailing slash (html_handling in deploy/wrangler.jsonc).
  trailingSlash: true,
};
