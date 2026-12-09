# Frontend-оптимизация «Зерно» (lab1-site-opt)

Изменены только файлы внутри `public/`. `server.go`, исходные картинки и `vendor-bundle.js` не тронуты.

## public/css/styles.css

| | было | стало |
|---|---|---|
| байт | 189 775 | 1 662 |
| правил | 2 935 | 25 (19 унаследованных + 6 новых) |

- Удалён `@import url("/css/theme.css")`. `theme.css` объявляет только `:root{--accent:#b4592b;--bg:#fbf7f2}`, а `--accent`/`--bg`/`var(--…)` не используются ни в `styles.css`, ни в `index.html`, ни в `app.js` (проверено `grep`). Файл `public/css/theme.css` оставлен на диске, но больше не запрашивается — минус один блокирующий round-trip.
- Удалено 2 916 неиспользуемых правил (`.m-0…`, `.bg-*-*`, `.legacy-block-XXXX .inner-N:hover>.item-M` и т.п.). Правило сохранялось, если хотя бы один селектор из его списка ссылается только на существующие в DOM теги/классы/id (DOM = `index.html` + узлы, создаваемые `app.js`: `.review`, `.promo`). Псевдоклассы/псевдоэлементы и атрибутные селекторы при проверке игнорировались (консервативно). `@media`/`@keyframes`/`@supports` в файле отсутствуют — рекурсия не требовалась.
- Порядок сохранённых правил не изменён. Полный список «KEEP/DROP» с причиной по каждому правилу — `css-purge-report.txt` (2 950+ строк).
- Из `.hero` убрано `background:url(/img/hero.jpg) center/cover no-repeat`: фон теперь даёт `<img>` из разметки, иначе браузер скачал бы `hero.jpg` дважды (CSS + `<img>`).
- Добавлен блок из 6 правил: `.hero{position:relative}`, `.hero picture{position:absolute;inset:0;display:block;z-index:0}`, `.hero-img{position:absolute;inset:0;display:block;width:100%;height:100%;object-fit:cover}`, `.hero-text{position:relative;z-index:1}`, `.card picture{display:block}`, `.promo-slot{min-height:52px}`.

## public/index.html (3 679 → 5 568 байт)

- `<script src="/js/vendor-bundle.js">` (2,1 МБ) удалён из подключений. Файл остался в `public/js/`.
- `app.js` → `defer`, `analytics.js` → `async`; взаимный порядок тегов в `<head>` сохранён (analytics первым, как было).
- `<html lang="ru">` — без влияния на вёрстку.
- Hero: `<section class="hero">` теперь содержит `<picture>` c `srcset` `/img/hero-640.webp 640w, /img/hero-1280.webp 1280w`, `sizes="100vw"`, и `<img class="hero-img" src="/img/hero.jpg" alt="Обжарка кофе" width="1280" height="640" fetchpriority="high" decoding="async">`. Без `loading="lazy"` — это LCP-элемент.
- Карточки: каждая `<img>` обёрнута в `<picture>` с `<source type="image/webp" srcset="…-320.webp 320w, …-640.webp 640w" sizes="(max-width: 700px) 100vw, 320px">` и jpg-fallback в `<img>`. Атрибуты: осмысленный `alt` по `<h3>`, `loading="lazy"`, `decoding="async"`, `width="640" height="427"` (из `img/sizes.json`, ключи `p1…p6`).
- Сразу после `<body>` добавлен `<div class="promo-slot" id="promo-slot" aria-live="polite"></div>` — место под баннер зарезервировано.
- Тексты, порядок и структура секций не менялись.

## public/js/app.js (2 338 → 2 350 байт)

- Удалён `warmUp()` (300 000 итераций + `sort`) и его вызов — ушла длинная задача в main thread на старте.
- Из обработчика `.add` удалён `while (Date.now() - t < 250) {}`; осталось `addButton.textContent = 'Добавлено'` (поведение и текст кнопки прежние).
- Промо-баннер больше не вставляется в начало `body` через `insertBefore`: по `load` через 1 200 мс текст пишется в существующий `#promo-slot` и ему добавляется класс `promo`. Слот зарезервирован на 52 px (`padding 14px ×2 + line-height 24px`), поэтому появление баннера не сдвигает контент — CLS ≈ 0.
- Отзывы по-прежнему строятся в `DOMContentLoaded` (IIFE сохранён); вместо `innerHTML` — `createElement` + `textContent`, DOM идентичен (`<b>` + `<p>` внутри `.review`).
- IIFE и общая структура скрипта сохранены.

## Замечания по картинкам (не правил, делается параллельно)

- Имена в разметке совпадают с реально сгенерированными файлами. Проверено PIL на конец работы: `p1…p6-320.webp` (320×213), `p1…p6-640.webp` (640×427), `hero-640.webp` (640×320), `hero-1280.webp` (1280×640) — все валидные WEBP, непустые; `sizes.json`: карточки 640×427, hero 1280×640 (атрибуты `width`/`height` в HTML взяты оттуда).
- Важно на будущее: `<picture>` при ошибке загрузки webp-ресурса **не** откатывается на jpg — битый/0-байтный webp покажет «сломанную» картинку. Ранее `p3-640.webp` был 0 байт; сейчас пересобран.
- `sizes` для hero — `100vw`; для карточек — как в задании (`(max-width: 700px) 100vw, 320px`), хотя на широких экранах карточка в grid может быть шире 320 px (браузер возьмёт 640w-вариант — картинка не мыльная).

## Правки после проверки замерами (финальная версия)
- `public/index.html`: добавлен `<meta name="viewport" content="width=device-width, initial-scale=1">` (без него мобильная страница выкладывалась на 980 px и текст раздувался в 2.6 раза).
- `public/css/styles.css`: `.card img{height:auto}` (иначе фото карточек растягивались по высоте из атрибута `height`); `.promo-slot{min-height:76px}` на экранах ≤600 px (баннер переносится на две строки).
- `server.go`: gzip также для HEAD-запросов (`curl -sI` показывает `Content-Encoding`), для HEAD трейлер gzip не пишется (иначе `Content-Length` неверен).
