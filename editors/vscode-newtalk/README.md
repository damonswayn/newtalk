# Newtalk for VS Code

Syntax highlighting for the [Newtalk](https://github.com/damonswayn/newtalk) programming language.

## Features

- Keyword highlighting (control flow, declarations, concurrency)
- String highlighting with `#{interpolation}` support
- Number, boolean, nil, and symbol literals
- Class, actor, trait, and module name highlighting
- Function and method name highlighting
- Comment highlighting
- Bracket matching and auto-closing
- Auto-indentation for braces

## Install (local development)

```bash
# Symlink into VS Code extensions directory
ln -s $(pwd) ~/.vscode/extensions/newtalk

# Reload VS Code (Cmd+Shift+P → "Reload Window")
```

Or copy the folder:

```bash
cp -r . ~/.vscode/extensions/newtalk
```

## Supported File Extensions

- `.nt`
