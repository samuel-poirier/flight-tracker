# Draw the status QR in process

The home board draws an Air Canada status QR in the server and inlines the SVG. Byte mode, error correction M, and versions 1 to 6 cover the status URL, and the page stays inside the standard library. A script or an image would need a content-policy change the board does not have.

## Considered options

`github.com/boombuler/barcode` pinned to one release. That would be the module's first dependency. The in-process encoder matches the reference matrices, so the library stays out.

## Consequences

Input longer than 106 bytes has no code. Every parsed flight gets an Air Canada link, with `c=AC`, including a title that names no carrier or names another airline. The card text stays the title's carrier, or only the number. The month and the timeline do not draw the code.
