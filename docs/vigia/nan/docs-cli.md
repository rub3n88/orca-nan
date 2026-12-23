# NaN from the terminal.

Find the task in the table, copy the command and open its guide if you need the options.

NaN’s official terminal tool, [`helmcode/nan-cli`](https://github.com/helmcode/nan-cli), shows your usage and configures coding tools. You can also manage dedicated GPUs, run agents and control automations.

**Using Claude Code or pi?** [Set up nan-gpu](#nan-gpu) to ask your agent for GPU quotes and track jobs.

## What you can do with it

| Task                                     | Command                            | Guide                                              |
| ---------------------------------------- | ---------------------------------- | -------------------------------------------------- |
| Install or update it                     | `nan --version`                    | [Install and update](/docs/cli-install)            |
| Sign in                                  | `nan auth`                         | [Sign in](/docs/cli-auth)                          |
| Configure your coding tools              | `nan setup`                        | [Configure your tools](/docs/cli-setup)            |
| Deploy models and run GPU jobs           | `nan gpu`                          | [Dedicated GPU](/docs/cli-gpu)                     |
| Run agents in your workspaces            | `nan run`, `nan runs`              | [Runs](/docs/cli-runs)                             |
| Control automations and review proposals | `nan automations`, `nan approvals` | [Automations and approvals](/docs/cli-automations) |
| Manage secrets                           | `nan secrets`                      | [Secrets](/docs/cli-secrets)                       |
| Get notified                             | `nan notifications`                | [Notifications](/docs/cli-notifications)           |

Add `--help` to any command to see its flags, for example `nan gpu --help`.

## nan-gpu

**We recommend the [nan-gpu skill](https://github.com/helmcode/community-skills/tree/main/skills/nan-gpu) for Claude Code and pi.** It helps your agent compare GPU quotes, follow a job and download its results through the CLI. Keep credentials and training records out of chat.

First, [install the CLI](/docs/cli-install) and run `nan auth login` on your own machine. Confirm the account and balance with `nan gpu status`. This session can spend GPU credit. [Manage GPU access and rentals](/docs/cli-gpu).

With Node.js and `npx` installed, run the command for your agent from the project root. Choose the project scope if prompted.

**Claude Code**

```bash
npx skills add https://github.com/helmcode/community-skills/tree/main/skills/nan-gpu -a claude-code
```

**pi**

```bash
npx skills add https://github.com/helmcode/community-skills/tree/main/skills/nan-gpu -a pi
```

Reopen your agent in the same project. Start the message with `/nan-gpu` in Claude Code or `/skill:nan-gpu` in pi. Try a free quote that needs no data or model.

> Compare Spot and on-demand for a five-minute Brownian motion simulation with 100 batches. Show the region, interruption risk, expiry and maximum total in EUR for each offer. Do not launch anything. Wait for me to choose an offer and approve the spending limit.

Check the total including startup and release. Give the agent a specific offer and a maximum in euros only when you want to proceed.

With CLI v0.2.22, you can ask your agent to [preview a Hugging Face script](/docs/cli-gpu#prepare-a-script-from-hugging-face) or review a [continuation plan](/docs/cli-gpu#set-a-continuation-budget). Have it wait for your approval before uploading code or enabling automatic purchases.

## The panel

Run `nan` with no arguments to open a panel with tabs. Move through them with the arrow keys:

| Tab     | What for                                                   |
| ------- | ---------------------------------------------------------- |
| Home    | The keys, and what each tab is for                         |
| Profile | Your account details                                       |
| Usage   | Tokens spent over 24 hours, 30 days and all time           |
| Models  | The models available and how much you have spent on each   |
| Costs   | What the same thing would have cost you at other providers |
| Setup   | Your API key and the automatic setup of tools              |
| About   | Version and links                                          |

The **Usage** tab is the fastest way to check your usage before starting a long agent session.

## If you would rather not install anything

That is perfectly reasonable. Go straight to your tool's page and copy the configuration block:

- [OpenCode](/docs/opencode)
- [Codex](/docs/codex)
- [Claude Code](/docs/claude-code)
- [Cursor](/docs/cursor)
- [VS Code and Copilot](/docs/vscode)
- [Cline](/docs/cline)
- [Zed](/docs/zed)
- [Other tools](/docs/other-tools)

You can configure coding tools manually. Launching managed GPU jobs requires the CLI.