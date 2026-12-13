# Gravity UI adapters

Тонкие Vue-обёртки над React-компонентами `@gravity-ui/uikit` через `veaury`:
`applyPureReactInVue` рендерит React-компонент без лишнего DOM-контейнера, пропсы
и `on*`-колбэки пробрасываются через `$attrs`.

```vue
<GButton view="action" size="l" @click="onCreate">Создать комнату</GButton>
<GTextInput v-model="name" size="l" placeholder="Например, Аня" />
```

Доступны также layout-обёртки Gravity: `GFlex`, `GBox`, `GRow`, `GCol`,
`GContainer`, `GDivider`, а для аккаунта — `GUser`.

Правила:

- все цвета, отступы, радиусы и типографика — только через `--g-*` токены;
- для раскладки используйте `GFlex`/`GBox`/`GRow`/`GCol`, не самописные flex/grid;
- `veaury` оборачивает Vue-детей React-компонентов в inline-элемент. В `base.css`
  `[data-use-vue-component-wrap]` и `[__use_react_component_wrap]` получают
  `display: contents !important`, иначе `Row`/`Col` видят обёртку вместо колонки,
  а иконки в кнопках не выравниваются;
- React-колбэки передаются в camelCase (`:onOpenChange`, `:onUpdate`), нативные
  DOM-события — через `@click`;
- `GModal` построен на `Dialog`, но заголовок/тело/футер собираются в Vue:
  `Dialog.Footer` использует React-контекст `Dialog`, который не переживает
  отдельный React-root от `veaury`;
- `GOverlay` — низкоуровневый `Modal` для полноэкранных сцен (игровой iframe);
- `GDrawer` — боковые панели (чат, журнал);
- `GTabs` собран из Gravity `Button`, потому что `Tabs` в uikit v8 требует
  React-контекст `TabProvider`;
- `GTable` — семантическая таблица на токенах Gravity. В продукте сейчас нет
  табличных экранов; при появлении data grid её нужно заменить на
  `@gravity-ui/table`.
