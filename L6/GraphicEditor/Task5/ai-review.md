# Критический разбор ответа AI-агента

## 1. Что AI понял правильно (✅)

- **Разделение as-is / to-be** — чётко по таблицам (§1, §6). Отличная структура.
- **`Picture` — источник истины по слоям**, мутации только через команды (§2.1, §4).
- **`MoveShapeToLayerCommand`** хранит `fromLayerId` / `fromIndex` (Memento-подход для обратимости) — правильно (§2.2).
- **`HitTestDeep` нужен флаг `includeHidden`** (по умолчанию `false`) — точное попадание (§2.1, §4).
- **`DrawVisitor` должен обходить слои в порядке Z-order** и пропускать `!visible` (§2.1, §4).
- **`Preview` остаётся в `EditorState`**, commit — команда (§3, §4).
- **`sf::View` не трогаем** — зум не входит в документ (§4, §6).
- **Обратная совместимость IO** — старый файл → один дефолтный слой (§2.5, §3C).
- **Не дублировать точку создания `MoveShapeToLayerCommand`** (§3, §5) — прямая отсылка к нашему TODO.

## 2. Что AI предположил без подтверждения (⚠️)

- **«Заменить `m_order` на `unordered_map<layerId, vector<shapeId>>`»** (§5, риск 1) — AI не учёл, что `m_order` используется везде (`HitTest`, `BuildShapeInfo`, `MoveShapeToIndex`, `ReorderCommand`, `GroupCommand`, `UngroupCommand`). Замена — ломающее изменение. Менее инвазивный вариант: добавить `layerId` каждой фигуре (или `unordered_map<shapeId, layerId>` в `Picture`), **не трогая `m_order`**.
- **`DeleteLayerCommand` через Memento** (§5, риск 3) — AI не заметил, что у нас **уже есть** `DeleteNestedCommand` с Memento. Для `DeleteLayerCommand` можно переиспользовать тот же паттерн.
- **`AddCommand(picture, shape, layerId)`** (§3C) — AI не учёл, что `AddCommand::Unexecute` должен возвращать фигуру в **тот же слой**. Это важно для обратимости.
- **«TimelineView — возможно, группировка по слоям»** (§4) — AI не учёл, что `TimelineView` уже группирует по группам (`GroupInterval`). Слои — отдельная сущность, их группировка в таймлайне — не тривиально.

## 3. Что AI пропустил (❌)

- **Не упомянул `EditorState::IsShapeVisible`** — сейчас он использует `HasShapeDeep` + `GetInterval`. С слоями он должен учитывать `Layer::visible`. AI сказал «HitTestDeep учитывает видимость», но не сказал про `IsShapeVisible`. А это **ключевое место** для рамки выделения (`EditorView::Render` вызывает `IsShapeVisible` для каждого selected id).
- **Не упомянул `ShapeListView`** — сейчас он показывает плоский список (`BuildShapeInfo`). С слоями он должен показывать дерево (слои → фигуры). AI предложил `LayersPanelView`, но не сказал, что делать с `ShapeListView`.
- **Не упомянул `BuildShapeInfo`** — это метод `Picture`, который строит `vector<ShapeInfo>` для `ShapeListView`/`TimelineView`. С слоями `ShapeInfo` должен знать `layerId`, иначе View не смогут отобразить слои.
- **Не учёл `ReorderCommand`** — сейчас он работает с `m_order`. Если фигура перемещается между слоями, `ReorderCommand` не должен её трогать.
- **Не упомянул `DeleteNestedCommand`** — он использует `ClonePicture()` (Memento). С слоями `ClonePicture` должен клонировать и слои (иначе Undo удаления фигуры потеряет информацию о слое).
- **Не упомянул `Document::ReplaceWith`** — `DeleteNestedCommand::Unexecute` вызывает `ReplaceWith`, который заменяет всё содержимое `Picture`. Если `Picture` теперь хранит `m_layers`, `ReplaceWith` должен их тоже заменять.

## 4. Потенциальные нарушения архитектурных границ

- **`LayersPanelView` возвращает `LayerPanelAction`** (§2.4) — правильно (View не пишет в модель). Но AI не уточнил, кто обрабатывает `LayerPanelAction`: `InputRouter` или новый `LayersPanelController`. Если `InputRouter` — он станет ещё толще.
- **`AddCommand` расширяется `layerId`** (§3C) — правильно, но AI не учёл, что `AddCommand` используется в тестах (`TestHelpers::AddRect`). Расширение сигнатуры сломает тесты. Нужен дефолтный параметр (`layerId = ""` → дефолтный слой).
- **`DrawVisitor` обходит слои** (§4) — правильно, но AI не учёл, что `DrawVisitor` сейчас принимает `preview` (для вложенных). С слоями `preview` должен применяться к фигурам независимо от слоя. AI сказал «preview не меняется», но не уточнил, что `preview` для скрытого слоя не должен рисоваться.
- **`DeleteLayerCommand` через Memento** (§5) — если использовать `ClonePicture`, это дорого (копия всего документа). AI сам это заметил, но не предложил альтернативу (например, хранить только фигуры слоя).

## 5. Мой исправленный план (to-be)

Основан на реальном коде (с учётом `DeleteNestedCommand`, `DrawVisitor` с `preview`, `EditorState::IsShapeVisible`).

1. **`Model/Picture.h`**:
    - Добавить `std::vector<Layer> m_layers` (порядок = Z-order слоёв).
    - Добавить `std::unordered_map<std::string, std::string> m_shapeToLayer` (id фигуры → id слоя). **Не менять** `m_order` — он остаётся глобальным порядком отрисовки.
    - `GetLayers()`, `FindLayer(id)`, `GetLayerIdOf(shapeId)` (глубокий поиск через `GetShapeDeep` + `m_shapeToLayer`).
    - `MoveShapeToLayer(shapeId, targetLayerId, targetIndex)` — обновляет `m_shapeToLayer` и `m_order`.
    - `SetLayerVisible(layerId, visible)`.
    - **`BuildShapeInfo`** — добавить `layerId` в `ShapeInfo`.
    - **`Clone()`** (для Memento) — клонировать и `m_layers`, и `m_shapeToLayer`.
    - **`ReplaceWith`** — заменять и `m_layers`, и `m_shapeToLayer`.

2. **`Model/EditorState.h`**:
    - `activeLayerId` (куда создаются фигуры).
    - **`IsShapeVisible`** — добавить проверку `Layer::visible` (через `Picture::FindLayer(GetLayerIdOf(id))->visible`).
    - `HasValidSelection` / `GetValidSelectedIds` — учитывать видимость слоя.

3. **`Commands/MoveShapeToLayerCommand.h`**:
    - Хранит `shapeId`, `targetLayerId`, `targetIndex`, `fromLayerId`, `fromIndex`.
    - `Execute`: сохраняет `fromLayerId = GetLayerIdOf(shapeId)`, `fromIndex = IndexOf(shapeId)`, вызывает `MoveShapeToLayer`.
    - `Unexecute`: `MoveShapeToLayer(shapeId, fromLayerId, fromIndex)`.

4. **`Commands/AddCommand.h`**:
    - Добавить дефолтный параметр `layerId = ""` (пустая строка = дефолтный слой).
    - `Execute`: если `layerId` пустой — использовать `Picture::GetDefaultLayerId()`.
    - `Unexecute`: `ExtractFigure`, но сохранять `layerId` для Redo.

5. **`View/DrawVisitor.h`**:
    - При обходе `GroupFigure` — проверять `preview` (как сейчас).
    - На уровне `EditorView::Render` — пропускать фигуры из `!visible` слоёв.

6. **`View/ShapeListView.h`**:
    - Показывать дерево: сверху слои, внутри — фигуры. Использовать `Picture::GetLayers()` + `GetOrderInLayer(layerId)`.
    - `ShapeInfo` теперь имеет `layerId` — использовать для группировки.

7. **`View/EditorView.h`**:
    - `Render`: обход по слоям (снизу вверх), внутри слоя — по `m_order`.
    - `DrawSelectionFrame`: для selected id — проверять `IsShapeVisible` (с учётом слоя).

8. **`IO/SaveService.h` / `LoadService.h`**:
    - Сохранять секцию `layers` (id, name, visible).
    - У каждой фигуры верхнего уровня — `layerId`.
    - `LoadService`: если секции нет — создать дефолтный слой, все фигуры в него.

9. **`Controller/ShortcutController.h` / `InputRouter.h`**:
    - **Единая точка** создания `MoveShapeToLayerCommand`.
    - **Не дублировать** в `ShortcutController`.

10. **`Controller/EditorWindowController.h`**:
    - Добавить `LayersPanelView` (или расширить `Toolbar`).
    - `m_camera` не трогать.

## 6. Итоговая оценка ответа AI

| Критерий                                                 | Оценка (0–5) | Комментарий                                                    |
|----------------------------------------------------------|--------------|----------------------------------------------------------------|
| Понял as-is / to-be                                      | 5            | Чётко, таблицы, §1 и §6                                        |
| Указал `MoveShapeToLayerCommand` с `fromLayer/fromIndex` | 5            | Memento-подход, обратимость                                    |
| Указал `HitTestDeep` с `includeHidden`                   | 5            | Точное попадание                                               |
| Указал `DrawVisitor` с обходом слоёв                     | 4            | Не учёл `preview` для скрытых слоёв                            |
| Указал `IsShapeVisible`                                  | 1            | **Пропустил** — критично для рамки выделения                   |
| Указал `BuildShapeInfo` + `layerId`                      | 1            | **Пропустил** — критично для `ShapeListView`                   |
| Указал `DeleteNestedCommand` + Memento                   | 1            | **Пропустил** — `Clone` должен клонировать слои                |
| Указал `ReplaceWith` + слои                              | 1            | **Пропустил** — `Unexecute` `DeleteNestedCommand` сломается    |
| Указал `AddCommand` с дефолтным `layerId`                | 3            | Предложил, но не учёл тесты                                    |
| Указал `LayersPanelView`                                 | 4            | Хорошо, но не сказал, кто обрабатывает `LayerPanelAction`      |
| Указал риски                                             | 4            | 4 риска, но не все (нет `DeleteNestedCommand`, `ReplaceWith`)  |
| Не нарушил границы слоёв                                 | 4            | View не пишет в модель — ок, но `InputRouter` станет ещё толще |

**Вывод:** AI дал **сильный** план (особенно `MoveShapeToLayerCommand`, `HitTestDeep` с `includeHidden`, `DrawVisitor` с обходом слоёв). Но он **пропустил четыре критичных места**, связанных с твоим реальным кодом: `IsShapeVisible`, `BuildShapeInfo`, `DeleteNestedCommand` (Memento `Clone`), `ReplaceWith`. Без этого реализация сломает Undo `DeleteNestedCommand` (фигура вернётся, но не в свой слой) и `ShapeListView` (не покажет слои). Также AI не учёл, что `AddCommand` используется в тестах — нужно дефолтное значение `layerId`.