# Warm theme and dashboard layout migration

## Goal and design reference

Migrate server-rendered pages toward `server/docs/references/dashboard-v2.png`, using the existing dashboard as the implementation reference. Paths below are relative to `server/` unless stated otherwise.

Migrate one page at a time. Preserve its routes, permissions, forms, live updates, and accessibility. Do not invent navigation destinations or change behavior just to match the screenshot.

## Current implementation

| File | Responsibility |
| --- | --- |
| `public/css/themes/warm.css` | Reusable, opt-in warm color theme. |
| `public/css/theme.css` | Existing base tokens and material-style rules; still needed. |
| `internal/webui/layout.templ` | `WebPage`, `WebPageWithTheme`, document structure, stylesheet links, shared controls, and legacy defaults. |
| `internal/webui/app.templ` | Dashboard sidebar, topbar, navigation, account controls, and main content. |
| `internal/webui/app_styles.templ` | Dashboard shell layout, breakpoints, and component styles. |
| `internal/webui/app_icons.templ` | Existing dashboard and component SVG icons. |
| `internal/webui/app_house.templ` | House/device list and weather-card markup. |
| `internal/webui/app_script.templ` | Dashboard-specific client behavior; not a general shell script. |

**The theme is reusable today; the dashboard shell is not yet a shared component.** Applying the theme does not add a sidebar, topbar, typography, spacing, or responsive layout.

The dashboard currently uses `WebPageWithTheme("App · Hata", "warm")`. Other pages continue to use their existing styling until explicitly migrated.

## Opting into the theme

### Whole page

```templ
templ ExamplePage() {
    @WebPageWithTheme("Example · Hata", "warm") {
        <main>
            <h1>Example</h1>
        </main>
    }
}
```

This puts `data-theme="warm"` on the body. `WebPage(title)` remains the unthemed wrapper, delegating to `WebPageWithTheme(title, "")`.

### Isolated section

```html
<section data-theme="warm">
    <!-- Descendants inherit warm color tokens. -->
</section>
```

Both page wrappers already load `/assets/css/theme.css`, followed by `/assets/css/themes/warm.css`. No additional link is needed inside their children. Another HTML host must load the warm stylesheet itself.

The theme sets its host's text color and background as well as color variables. Nested sections receive a background; they do not automatically become cards. Elements rendered outside a themed section do not inherit its theme.

## Color tokens

Treat `public/css/themes/warm.css` as the source of truth. Use these semantic variables instead of duplicating hex values or introducing page-specific aliases.

| Token | Use |
| --- | --- |
| `--bg` | Page/section background. |
| `--surface` | Cards, sidebar, and other surfaces. |
| `--surface-high` | Raised controls and hover surfaces. |
| `--text` | Primary text. |
| `--muted` | Secondary labels and inactive controls. |
| `--border` | Subtle borders and dividers. |
| `--accent` | Amber icons and accents. |
| `--accent-hover` | Accent foreground in hover states. |
| `--primary-container` | Selected navigation and highlighted control backgrounds. |
| `--accent-surface` | Subdued amber icon-tile background. |
| `--accent-border` | Border around accented containers. |

The theme also sets `color-scheme: dark`. It currently contains **colors only**. Error/status colors, typography, spacing, radii, and elevation remain in existing styles. Do not silently redesign status colors when migrating a page.

Many base tokens in `public/css/theme.css` are defined only on bodies containing `.app-screen`, `.me-screen`, or `.material-screen`. A newly themed page without those markers will not automatically receive those tokens. When extracting a shared shell, make its required non-color tokens available explicitly; do not add `.app-screen` merely to obtain them.

## Theme versus layout

Keep these concerns separate:

- **Theme:** reusable semantic colors in `public/css/themes/warm.css`.
- **Shell:** sidebar, topbar, main-content positioning, responsive navigation, and shared typography.
- **Page:** its title, content grid, forms, and page-specific behavior.
- **Component:** card/control markup and state-specific styling.

The shell currently depends on `body:has(.app-screen)` and `.dashboard-*` selectors in `app_styles.templ`. Copying the sidebar markup alone will not reproduce the layout. Calling `appPageStyles()` on unrelated pages also brings dashboard-specific card and dialog styling.

### Recommended shared-shell extraction

Before migrating multiple pages to the full layout:

1. Extract the sidebar/topbar markup from `app.templ` into a shared Templ wrapper accepting page content through `{ children... }`.
2. Give the shell an explicit marker, such as a dedicated shell class. This is a proposed API, not an existing component.
3. Extract shell-only CSS from `app_styles.templ`; replace shell selectors tied to `.app-screen` with the shared marker. Leave device, weather, shopping, and light-dialog rules with their components/pages.
4. Supply navigation state, title, account name, house list, active house, and house-selector return path as explicit data where needed. Do not hard-code every page's active tab to Overview or its return path to `/app`.
5. Put shared content inside the wrapper's existing `<main>`; do not produce nested `<main>` elements or duplicate account/house controls.
6. Migrate the dashboard to the shared wrapper first and check for regressions before migrating other pages.

Do not import `appPageScript()` wholesale into a shared shell. Extract only behavior actually needed by the shared controls. Keep page-specific scripts on their pages.

## Per-page migration checklist

1. Read the target page, its data model, relevant handlers, and applicable `AGENTS.md` instructions.
2. Decide whether this is a color-only migration or a full shell migration. Do not treat them as equivalent.
3. Opt into the warm theme. For a full layout migration, use the shared shell once extracted.
4. Remove conflicting page-specific layout rules only where superseded. Preserve content and functionality.
5. Replace hard-coded visual colors with semantic tokens. Inspect inputs, buttons, links, focus rings, dialogs, badges, and every interactive state—not just the main card background.
6. Retain form methods/actions, hidden fields, house IDs, CSRF fields where present, Datastar attributes, refresh targets, and accessible names.
7. Check long titles, missing values, empty lists, errors, offline states, and mobile layouts.
8. Check the original dashboard and an unmigrated page for unintended changes.

## CSS pitfalls

- **Inheritance:** component-level custom properties override inherited theme values. Remove redundant mappings rather than maintaining a second palette on each card.
- **Specificity and order:** base rules use selectors such as `body:has(.app-screen)`. The warm stylesheet includes `body[data-theme="warm"]` to match their specificity and loads after the base stylesheet. Preserve this order. A later or more-specific declaration can still override the theme.
- **Legacy globals:** `layout.templ` contains inline default layout and control styles, including hard-coded colors. Theme variables do not override a literal color on a child. Inspect computed styles and add appropriately scoped component/shell rules rather than broad global overrides.
- **Scoped coverage:** section-level theming does not theme siblings, ancestors, or separately rendered overlays. Confirm where dialogs and replaced fragments actually live.
- **State coverage:** check hover, focus, selected, disabled, refreshing, and offline states. A correct default background does not prove that the component is fully themed.
- **No palette duplication:** keep color literals in the theme, not in new `.dashboard-*` aliases or repeated per-component blocks.

## Responsive reference

The existing dashboard shell uses a fixed `20rem` sidebar and `3.125rem` gutters on desktop. At `64rem` viewport width and below, it switches to a compact header layout; additional adjustments occur at `42rem`. Inspect the current CSS before changing or extracting these rules.

Reusable components should respond to their available width, not only the viewport. For example, the weather card uses a named inline-size container, `weather-card`, with compact layouts at `24rem` and `17rem` content widths. Its desktop maximum width is `29.625rem` (474px); that is a component-specific reference size, not a universal card width.

Preserve `min-width: 0`, wrapping, and reduced-motion behavior. Check for horizontal overflow in narrow content columns as well as on mobile screens.

## Verification

After changing Templ/CSS implementation, run from `server/`:

```sh
go tool templ generate ./internal/webui
ror ai:build
```

Do not edit generated `*_templ.go` files by hand. Run `git diff --check` from the repository root and inspect the actual changed files before committing.

A successful build does not verify appearance. In a browser, compare with the reference and inspect computed colors. Check desktop, narrow desktop columns, mobile, keyboard focus, menus, dialogs, and relevant loading/error states. Report what was actually checked and disclose any missing visual verification.

Only add tests or commit when requested. A documentation-only update does not require regenerating templates or building the server.
