# Code style

- Keep comments sparse: only for genuinely non-obvious mechanics, not one per block.

# Frontend migration (`web-old` → `web`)

`web` is the shadcn/Tailwind rewrite of the antd frontend in `web-old`. Apart from
the UI layer, `web` should behave exactly like `web-old` — same validations, same
field formats, same conditions. When the two differ, `web-old` is the reference.

`web-old` is deprecated and read-only: never modify it (code or locales). New
features and fixes go into `web` only.

Different on purpose, so `web-old` is no reference there:

- **Name.** The product is Door. Old names keep working for existing installs: see
  `object/legacy_name.go` and `routers/legacy_cookie.go`.
- **Menu and dashboard.** Pages are grouped by task (`web/src/lib/nav.ts`); the dashboard
  has no MFA figures and draws sign-ins as a 30-day chart.
- **Access tab** of an application (`ApplicationAccessTab.tsx`) instead of the two sign-up
  switches of the Authentication tab.

Not migrated on purpose:

- **AI assistant.** The `aiAssistantUrl` config, its header button and the iframe
  drawer (`Conf.AiAssistantUrl` / `renderAiAssistant()` in `web-old/src/App.js`,
  the `ai-assistant` entry of `WidgetItemTree`) are dropped. Do not port them.
- **Web3 providers.** The `Web3` category (MetaMask, Web3-Onboard) was removed
  from the backend and `web`. Do not port `web-old`'s wallet sign-in code.
