# init.js provenance

`init.js` in this directory is written from the behaviour specification in
docs/SENDMESSAGE-SPEC.md. The author must not open the official
`init_js.dart` / `init.js` text while writing it. The spec lists every global
name, method name, message field and quirk that scripts depend on.

Interface names (globals, methods, message fields, constructor parameter
names) are required for compatibility with existing ComicSource scripts and
are not creative expression. The code that wraps them is original.
