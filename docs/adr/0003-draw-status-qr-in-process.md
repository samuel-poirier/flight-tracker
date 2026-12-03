# Draw the status QR in process

The home board draws an Air Canada status QR in the server and inlines the SVG. Byte mode, error correction M, and versions 1 to 6 cover the status URL, and the page stays inside the standard library. A script or an image would need a content-policy change the board does not have.

## Considered options

`github.com/boombuler/barcode` pinned to one release. That would be the module's first dependency. The in-process encoder matches the reference matrices, so the library stays out.

## Consequences

Input longer than 106 bytes has no code. Only Air Canada, and Jazz sent as Air Canada, get a link. The month and the timeline do not draw the code.
