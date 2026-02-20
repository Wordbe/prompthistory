# VHS Demo Script for prompthistory
# Run: vhs demo.tape

Output assets/demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 1200
Set Height 700
Set Theme "Catppuccin Mocha"

# Start
Type "prompthistory"
Enter
Sleep 2s

# Navigate session list
Sleep 1s
Down
Sleep 500ms
Down
Sleep 500ms
Down
Sleep 500ms

# Open a session
Enter
Sleep 2s

# Scroll in session
Type "j"
Sleep 300ms
Type "j"
Sleep 300ms
Type "j"
Sleep 300ms
Type "j"
Sleep 1s

# Go back
Escape
Sleep 1s

# Open search
Type "/"
Sleep 500ms

# Type search query
Type "TUI"
Sleep 500ms
Enter
Sleep 2s

# Navigate results
Down
Sleep 500ms
Down
Sleep 500ms

# Cancel search
Escape
Sleep 1s

# Show stats
Type "s"
Sleep 2s

# Scroll stats
Type "j"
Sleep 300ms
Type "j"
Sleep 300ms
Type "j"
Sleep 1s

# Go back
Escape
Sleep 1s

# Toggle grouping
Type "g"
Sleep 1s
Type "g"
Sleep 1s

# Show help
Type "?"
Sleep 2s

# Close help
Escape
Sleep 1s

# Quit
Type "q"
Sleep 500ms
