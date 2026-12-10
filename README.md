[中文](README_CN.md) [English](README.md)

# Claude Code Multi-Agent Workflow System

[![Run in Smithery](https://smithery.ai/badge/skills/stellarlinkco)](https://smithery.ai/skills?ns=stellarlinkco&utm_source=github&utm_medium=badge)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![Claude Code](https://img.shields.io/badge/Claude-Code-blue)](https://claude.ai/code)
[![Version](https://img.shields.io/badge/Version-6.x-green)](https://github.com/stellarlinkco/myclaude)

> AI-powered development automation with multi-backend execution (Codex/Claude/Gemini/Grok/OpenCode)

## Quick Start

```bash
npx --yes github:octave-wjq/myclaude
```

This fork installs a lightweight codeagent worker by default: Claude orchestrates, and the configured worker implements and tests, with auto permissions and up to 3 concurrent workers. It uses Grok's current `streaming-messages-json` protocol and prevents recursive delegation. codeagent is a CLI invoked through the shell; no extra MCP server is required.

**Run the same command on machines with an existing myclaude installation.** It overwrites the wrapper, Claude/shared codeagent skills and built-in worker defaults; `--update` does the same. Claude settings, backend credentials, custom agents and unrelated CLAUDE.md content are preserved. Originals are backed up under `~/.codeagent/backups/`; failed writes roll back. The default installer does not reinstall large frameworks or global hooks.

Prerequisites: Node.js 18+, Git, curl, and an installed/authenticated Grok CLI (`grok login`). Add `~/.claude/bin` and Grok to PATH. Configure Claude credentials on each machine; the installer never copies the publisher's credentials. Restart Claude/Codex sessions after updating.

Release binaries are pinned to the package version and verified with SHA256 and `--version` before replacement. To build the packaged source locally, append `--build-from-source` (Go 1.25+ required). To pin a release: `npx --yes github:octave-wjq/myclaude#v6.8.6`. Existing non-JSON `~/.codeagent/config.*` files must be migrated to config.json first; conflicting configurations fail explicitly without overwriting files.

Short aliases resolve to the current model id: `gpt` / `astra` → `gpt-6.2-astra` and `sol` / `gpt-sol` → `gpt-6.2-sol` (codex), `grok` → `grok-4.7`, `deepseek` → `deepseek-v4-pro`, `flash` → `deepseek-flash`. Explicit ids and provider-qualified names pass through unchanged. `--effort` is an alias for `--reasoning-effort`; DeepSeek forwards it to the Claude CLI as `--effort`. Grok network failures retry at most once by default; set `GROK_MAX_RETRIES` to explicitly override. The wrapper does not bake in a model or reasoning effort. For each backend it uses `--model` / `--reasoning-effort` (or an agent preset's explicit `model` / `reasoning`), then `CODEAGENT_<BACKEND>_MODEL` and `CODEAGENT_<BACKEND>_REASONING_EFFORT` (for example `CODEAGENT_GROK_MODEL`; DeepSeek also has `CODEAGENT_DEEPSEEK_SMALL_MODEL`), then `backends.<backend>.model`, `backends.<backend>.reasoning_effort`, and `backends.deepseek.small_model` in `~/.codeagent/models.json`. `--config` overrides the viper config file only; models.json stays next to the existing `base_url` / `api_key` entries. When both values are empty the wrapper omits `--model` and `--reasoning-effort`. DeepSeek returns `deepseek backend requires model: set --model, CODEAGENT_DEEPSEEK_MODEL or backends.deepseek.model` when neither its main model nor `small_model` is set, and an unset `small_model` uses the main model. Example: `"backends": { "grok": { "model": "grok-4.7", "reasoning_effort": "xhigh" }, "deepseek": { "base_url": "...", "api_key": "...", "model": "deepseek-v4-pro", "small_model": "deepseek-flash" } }`. If installed, `~/.grok/bin/grok-proxy-wrapper` is used directly so stale Claude PATH values cannot bypass it. This machine-specific launcher is preserved by the installer. Match HTTP/SOCKS schemes to the actual listener ports. For stalled tasks, inspect `~/.grok/logs/unified.jsonl` and the proxy service logs: connection retries are not model thinking time.

The original optional module menu remains available with `--legacy`. Existing unrelated modules are retained and can be removed with the original uninstall command. The Grok end-to-end flow was verified on macOS. Six platform binaries are published; Windows `/dev/stdin` pipeline compatibility is not verified, so use WSL for Grok.

## Modules Overview

| Module | Description | Documentation |
|--------|-------------|---------------|
| [do](skills/do/README.md) | **Recommended** - 5-phase feature development with codeagent orchestration | `/do` command |
| [omo](skills/omo/README.md) | Multi-agent orchestration with intelligent routing | `/omo` command |
| [bmad](agents/bmad/README.md) | BMAD agile workflow with 6 specialized agents | `/bmad-pilot` command |
| [requirements](agents/requirements/README.md) | Lightweight requirements-to-code pipeline | `/requirements-pilot` command |
| [essentials](agents/development-essentials/README.md) | 11 core dev commands: ask, bugfix, code, debug, docs, enhance-prompt, optimize, refactor, review, test, think | `/code`, `/debug`, etc. |
| [sparv](skills/sparv/README.md) | SPARV workflow (Specify→Plan→Act→Review→Vault) | `/sparv` command |
| course | Course development (combines dev + product-requirements + test-cases) | Composite module |
| claudekit | ClaudeKit: do skill + global hooks (pre-bash, inject-spec, log-prompt) | Composite module |

### Available Skills

Individual skills can be installed separately via `npx --yes github:octave-wjq/myclaude --legacy --list` (skills bundled in modules like do, omo, sparv are listed above):

| Skill | Description |
|-------|-------------|
| browser | Browser automation for web testing and data extraction |
| codeagent | codeagent-wrapper invocation for multi-backend AI code tasks |
| codex | Direct Codex backend execution |
| dev | Lightweight end-to-end development workflow |
| gemini | Direct Gemini backend execution |
| product-requirements | Interactive PRD generation with quality scoring |
| prototype-prompt-generator | Structured UI/UX prototype prompt generation |
| skill-install | Install skills from GitHub with security scanning |
| test-cases | Comprehensive test case generation from requirements |

## Installation

```bash
# Interactive installer (recommended)
npx --yes github:octave-wjq/myclaude --legacy

# List installable items (modules / skills / wrapper)
npx --yes github:octave-wjq/myclaude --legacy --list

# Detect installed modules and update from GitHub
npx --yes github:octave-wjq/myclaude --legacy --update

# Custom install directory / overwrite
npx --yes github:octave-wjq/myclaude --legacy --install-dir ~/.claude --force
```

`--update` detects already installed modules in the target install dir (defaults to `~/.claude`, via `installed_modules.json` when present) and updates them from GitHub (latest release) by overwriting the module files.

### Module Configuration

Edit `config.json` to enable/disable modules:

```json
{
  "modules": {
    "bmad": { "enabled": false },
    "requirements": { "enabled": false },
    "essentials": { "enabled": false },
    "omo": { "enabled": false },
    "sparv": { "enabled": false },
    "do": { "enabled": true },
    "course": { "enabled": false }
  }
}
```

## Workflow Selection Guide

| Scenario | Recommended |
|----------|-------------|
| Feature development (default) | `/do` |
| Bug investigation + fix | `/omo` |
| Large enterprise project | `/bmad-pilot` |
| Quick prototype | `/requirements-pilot` |
| Simple task | `/code`, `/debug` |

## Core Architecture

| Role | Agent | Responsibility |
|------|-------|----------------|
| **Orchestrator** | Claude Code | Planning, context gathering, verification |
| **Executor** | codeagent-wrapper | Code editing, test execution (Codex/Claude/Gemini/Grok/OpenCode) |

## Backend CLI Requirements

| Backend | Required Features |
|---------|-------------------|
| Codex | `codex e`, `--json`, `-C`, `resume` |
| Claude | `--output-format stream-json`, `-r` |
| Gemini | `-o stream-json`, `-y`, `-r` |
| OpenCode | `opencode`, stdin mode |

## Directory Structure After Installation

```
~/.claude/
├── bin/codeagent-wrapper
├── CLAUDE.md              (installed by default)
├── commands/              (from essentials module)
├── agents/                (from bmad/requirements modules)
├── skills/                (from do/omo/sparv/course modules)
├── hooks/                 (from claudekit module)
├── settings.json          (auto-generated, hooks config)
└── installed_modules.json (auto-generated, tracks modules)
```

## Documentation

- [codeagent-wrapper](codeagent-wrapper/README.md)
- [Plugin System](PLUGIN_README.md)

## Troubleshooting

### Common Issues

**Codex wrapper not found:**
```bash
# Select: codeagent-wrapper
npx --yes github:octave-wjq/myclaude --legacy
```

**Module not loading:**
```bash
cat ~/.claude/installed_modules.json
npx --yes github:octave-wjq/myclaude --legacy --force
```

**Backend CLI errors:**
```bash
which codex && codex --version
which claude && claude --version
which gemini && gemini --version
```

## FAQ

| Issue | Solution |
|-------|----------|
| "Unknown event format" | Logging display issue, can be ignored |
| Gemini can't read .gitignore files | Remove from .gitignore or use different backend |
| Codex permission denied | Set `approval_policy = "never"` in ~/.codex/config.yaml |

See [GitHub Issues](https://github.com/stellarlinkco/myclaude/issues) for more.

## License

AGPL-3.0 - see [LICENSE](LICENSE)

### Commercial Licensing

For commercial use without AGPL obligations, contact: support@stellarlink.co

## Support

- [GitHub Issues](https://github.com/stellarlinkco/myclaude/issues)
