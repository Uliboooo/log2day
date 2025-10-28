# log2day

`log2day` is a command-line tool that summarizes your daily shell command history using an AI service.

It reads your Zsh history, processes it, and analyze it to Apple intelligence to generate a summary of your tasks for the day.

## Requires

* readable ~/.zsh_history file
* turn on zsh history features (setopt EXTENDED_HISTORY)
* tunnable Apple Intelligence

## How to Use

1.  **Place the `call_ai` executable in the same directory as `log2day`.**
2.  Run the `log2day` executable:
    ```bash
    ./log2day
    ```
3.  The tool will output a summary of your day's command-line activity.

## Prerequisites

- Zsh shell (as it reads `.zsh_history`).
- The `call_ai` executable must be present in the same directory as the `log2day` executable.
- macOS 26+ (for Apple intelligence api)

