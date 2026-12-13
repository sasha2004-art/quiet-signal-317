# DESIGN.md — Gravity UI

Дизайн-система комнаты Яндекс Игр. Источник истины для визуального слоя `web/`.
Бизнес-логика, API, роутинг и пропсы/события Vue-компонентов не меняются.

## 1. Стек

| Слой | Решение |
|---|---|
| UI-кит | `@gravity-ui/uikit` 8.x, официальные токены `--g-*` |
| Иконки | официальные SVG-path Gravity через `GIcon` (один набор), `@gravity-ui/icons` установлен для React-сценариев |
| Мост Vue ↔ React | `veaury` + `applyPureReactInVue` |
| React | 19, `createRoot`, `setVeauryOptions` в `main.ts` |
| Шрифты | YS Text / YS Display; Gravity-токены семейств переопределены в `tokens.css` |
| Тема | `GThemeProvider` (`Provider theme="light"`), светлая; тёмная включается одним пропсом `theme` |

Обёртки: `web/src/components/gravity/`. `README.md` рядом описывает ограничения моста.

## 2. Сетка и отступы

- Только `--g-spacing-1…10` (шаг 4 px). Никаких «на глаз» 13/17/23 px.
- Радиусы: `--g-border-radius-s/m/l/xl`.
- Контейнер страницы: `--app-content-width: 1120px`, центрируется, боковые поля `--g-spacing-6`
  (на мобильном `--g-spacing-4`).
- Никаких `100vw`. `html, body { overflow-x: clip }`.
- Один вертикальный ритм: заголовок → описание → контент, gap `--g-spacing-2/4/6`.

## 3. Типографика

- `GText` с вариантами Gravity: `display-2` (h1), `header-1` (h2), `subheader-2` (h2 в доке/панелях
  и h3 карточек), `body-1/body-2` (текст), `caption-2` (подписи).
- Иерархия без перескоков: h1 → h2 → h3. На экране комнаты h1 скрыт (`sr-only`), h2 — «Игры»
  и «Участники», h3 — названия игр.
- Заголовки — YS Display 500, тело — YS Text 400/500, один цвет `--g-color-text-primary`.
- Без uppercase-лейблов, letter-spacing и mono «для красоты». Mono — только код комнаты,
  время и журнал.

## 4. Цвет и поверхности

- Один акцент: `--g-color-base-brand` (янтарный Gravity). Он же — primary-кнопка, выбранная
  карточка игры.
- Бренд-марка — официальная красная «Я» Yandex (`--brand-yandex-red`, YS Text Bold) и подпись
  «Игры Комнаты». Это brand-ассет, а не второй UI-акцент.
- Нейтральные поверхности: `--g-color-base-background` (белый), `--g-color-base-generic-ultralight`
  (фон страницы), `--g-color-line-generic` (1 px границы).
- Семантика статусов: `success` (готов), `danger` (нет связи/ошибка), `warning` (хост/выбрано),
  `info` (в игре). Других цветов нет.
- Градиенты, «стеклянные» панели, фиолетовые акценты и цветные тени запрещены.
- Глубина: 1 px граница; тень — только у модалок/шторок и активной карточки карусели средствами
  Gravity (`--g-color-sfx-shadow`). Никаких офсетных чёрных теней.

## 5. Компоненты

| Задача | Компонент |
|---|---|
| Действия | `GButton` (`view="action"`, `normal`, `outlined`, `flat`, `outlined-success`, `flat-danger`) |
| Поля | `GTextInput`, `GTextArea`, `GCheckbox`, `GSelect` |
| Раскладка | `GFlex`, `GBox`, `GRow`, `GCol`, `GContainer`, `GDivider` |
| Контейнеры | `GCard` (один уровень вложенности), `GTable` |
| Карусель игр | `GCard type="selection"` + `GFlex`/`GBox`, `GButton` для стрелок; 3D — CSS `perspective`/`rotateY` |
| Пользователи | `GUser` (аккаунт), `GAvatar` + `GFlex` (участники) |
| Модалки | `GModal` (Dialog shell), `GOverlay` (полноэкранный Modal), `GDrawer` |
| Статусы | `GLabel`, `GAlert`, `GLoader`, `GSkeleton` |
| Текст | `GText` |
| Иконки | `GIcon` (SVG-path Gravity) |

Правила:

- `class`/`style` на React-компоненты передаются через `useGravityProps` (`class` → `className`,
  `style` → React-объект). Scoped CSS не цепляется к React-корню напрямую — используйте
  обёртку или `:deep(.g-card)`.
- Раскладка — `GFlex`/`GBox`/`GRow`/`GCol`, а не самописные flex/grid-контейнеры.
- `veaury` оборачивает Vue-детей React-компонентов в inline-элемент. В `base.css` для
  `[data-use-vue-component-wrap]` и `[__use_react_component_wrap]` стоит `display: contents !important`,
  иначе `Row`/`Col` видят обёртку вместо колонки, а иконки в кнопках не выравниваются.
- Одна карточка — один уровень. Внутри `GCard` не должно быть `GCard`.
- Иконка — только из официального набора Gravity, не emoji.
- Все кнопки — `GButton`; все поля — `GTextInput`/`GTextArea`; не самописные.

## 6. Состояния

Для каждого интерактивного элемента:

- `hover` — один сигнал (фон/граница Gravity).
- `focus-visible` — встроенное кольцо Gravity; не отключать.
- `disabled` — нативный `disabled` + `cursor: not-allowed`.
- `loading` — `GButton loading`, `GLoader`, `GSkeleton`; текст не прыгает.
- Ошибки — `GAlert theme="danger"`, не красная самописная плашка.
- Пустые состояния — текст `GText color="hint"`, без пустых карточек-заглушек.

## 7. Адаптив

- Home: `GRow` + `GCol :size="{ xs: 12, m: 6 }"` — две колонки от 768 px, одна ниже.
- Room: горизонтальная 3D-карусель `GameDeck`; карточка 320 px, обложка 160 px, боковые карточки
  под углом 26°, глубина `translateZ`, активная центрируется. Стрелки `GButton` по краям,
  клавиши ←/→, wheel, swipe.
- ≤ 1100 px карточка 300 px; ≤ 900 px — 280 px; ≤ 640 px — 260 px и обложка 120 px,
  боковые стрелки скрываются, остаётся swipe. Гость может листать карусель, но не выбирать игру.
- ≤ 900 px док становится статичным, подсказка в топбаре скрывается.
- ≤ 640 px скрываются префикс `ROOM #`, копирование в топбаре и подпись аккаунта;
  кнопки занимают доступную ширину, шторки ограничены `max-width: 100%`.
- Проверено: 1440×900 и 375×812; горизонтального скролла нет (`scrollWidth === innerWidth`).

## 8. Аудит: что убрано

| Было | Стало |
|---|---|
| Градиентные фоны `MetroBackground`, пастельные градиенты карточек | Однотонный `--g-color-base-generic-ultralight` |
| Толстые чёрные обводки 3–4 px и офсетные тени `0 10px 0` | 1 px `--g-color-line-generic`, тень только у оверлеев |
| Вложенные карточки (карточка в карточке) на Home/Room | Один уровень `GCard`; док и панели — плоскости |
| Emoji вместо иконок (👤 💬 🎮 ⏱️ ✖ ➔) | Официальные SVG-path Gravity через `GIcon` |
| Uppercase-лейблы «ЧАТ ЛОББИ», «ХОСТ», «В ИГРЕ» | Sentence case, `GLabel`/`GText` |
| Фиолетовый акцент и разноцветные бейджи | Янтарный бренд + нейтрали + семантические статусы |
| Самописные кнопки/инпуты/модалки | `GButton`, `GTextInput`, `GModal`, `GDrawer` |
| Самописные flex/grid-контейнеры, разделители, строки журнала | `GFlex`, `GBox`, `GRow`, `GCol`, `GDivider` |
| Самописные карточки участников и аккаунта | `GFlex` + `GAvatar` + `GLabel`; аккаунт — `GUser` |
| Пунктирные пустые слоты и карточка запуска | `GButton` «Свободно» и `GCard` для launched bar |
| 3D-карусель с градиентными подложками, тяжёлыми тенями и пружинами | 3D-глубина на `translateZ`/`rotateY`, карточки `GCard`, одна Gravity-тень |
| Пузыри чата и строки журнала | `GCard` + `GFlex`; журнал — `GFlex` + `GDivider` |
| Дублирующие подписи и декоративные точки | Один заголовок, статус текстом, без точек-украшений |

## 9. Проверка

```bash
pnpm --dir web build          # vue-tsc + vite build
pnpm --dir web exec playwright test
```

E2E покрывает создание/вход, выбор игры, ready/launch, F5, смену игры, host transfer,
offline→online. Скриншоты проверены на 1440×900 и 375×812.
