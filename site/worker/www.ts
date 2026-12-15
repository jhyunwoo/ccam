// www.ccam.dev: a separate Worker (deploy/www.jsonc) that sends every request
// to the same path on ccam.dev, so the site's pages keep skipping the Worker.
// Page addresses have no trailing slash, so it drops one here: an old
// address takes one redirect, not two.
export default {
  fetch(req: Request): Response {
    const url = new URL(req.url);
    url.protocol = "https:";
    url.hostname = "ccam.dev";
    url.port = "";
    if (url.pathname !== "/") url.pathname = url.pathname.replace(/\/+$/, "");
    return Response.redirect(url.toString(), 301);
  },
};
