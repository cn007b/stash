JetBrains
-

[GoLand](https://www.jetbrains.com/help/go/getting-started.html)
[http-client](https://examples.http-client.intellij.net/)

````sh
subl /Users/$USER/Library/Application\ Support/JetBrains/GoLand2026.3/options/recentProjects.xml
subl /Users/$USER/Library/Application\ Support/JetBrains/WebStorm2026.2/options/recentProjects.xml
````

Inlay Hints: Usages, Code author.

Live templates:
````sh
# php
d1 - file_put_contents('/tmp/debug.log', var_export($END$, 1)."\n", FILE_APPEND); /// tail -f /tmp/debug.log

# js
l - console.log($END$);
````

`.editorconfig`:

````sh
indent_style = space
indent_size = 4

end_of_line = lf
charset = utf-8
trim_trailing_whitespace = true
insert_final_newline = true

[*.md]
trim_trailing_whitespace = true

[package.json]
indent_size = 2
````

#### PhpStorm

Plugins:
* PhpInspectionsEA.
* Symfony2 Plugin.
* PHP Annotation.
* Lines Sorter.

Keys:
* `Shift+Enter` Show intention actions (quick fixes).
* `Ctrl+Alt+T` Surround with.
* `Ctrl+Alt+M` Extract method refactoring.
* `Ctrl+Alt+O` Optimize imports (delete non-used imported classes).

#### GoLand

[File watchers](https://monosnap.com/file/HHVwIfCi5rwezBvUx3tEftZdU5icCh):
````sh
# go fmt
$GoExecPath$
fmt $FilePath$
````

#### IntelliJ IDEA

Plugins: Lombok, Checkstyle.

````
Settings > Code Style > Java > Imports > General > Class count to use import with '*'
````
