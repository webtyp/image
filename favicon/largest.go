package favicon

// LargestIcon is the file name of the biggest picture of the app's logo (docs/logo/logo.png at 512 px, transparency
// kept), served at the site root: browser code that needs the logo itself, such as a printed letterhead with no logo
// of its own, reads "/" + LargestIcon. No build tag: it is only a name, the browser may import it.
const LargestIcon = "icon-512.png"
