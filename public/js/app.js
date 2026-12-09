// Скрипт сайта «Зерно»: отзывы и промо-баннер. Скрипт подключён с defer,
// поэтому DOM к моменту выполнения уже разобран.
(function () {
  document.addEventListener('DOMContentLoaded', function () {
    // Отзывы строятся скриптом в уже существующий контейнер #reviews-list.
    var seededReviews = [
      ['Анна', 'Лучший кофе в городе, заказываю уже второй год.'],
      ['Пётр', 'Эфиопия просто космос. Привозят быстро, зерно свежее.'],
      ['Мария', 'Брала в подарок, получатель в восторге.'],
      ['Игорь', 'Хороший эспрессо-купаж, пью каждое утро.']
    ];
    var reviewList = document.getElementById('reviews-list');

    seededReviews.forEach(function (reviewEntry) {
      var reviewCard = document.createElement('div');
      reviewCard.className = 'review';

      var reviewerName = document.createElement('b');
      reviewerName.textContent = reviewEntry[0];

      var reviewBody = document.createElement('p');
      reviewBody.textContent = reviewEntry[1];

      reviewCard.appendChild(reviewerName);
      reviewCard.appendChild(reviewBody);
      reviewList.appendChild(reviewCard);
    });

    // Кнопки «В корзину»: только смена подписи, без синхронной блокировки main thread.
    document.querySelectorAll('.add').forEach(function (addButton) {
      addButton.addEventListener('click', function () {
        addButton.textContent = 'Добавлено';
      });
    });
  });

  // Промо-баннер пишется в заранее зарезервированный слот (#promo-slot),
  // поэтому появление текста не сдвигает контент ниже (CLS ≈ 0).
  window.addEventListener('load', function () {
    setTimeout(function () {
      var promoSlot = document.getElementById('promo-slot');
      if (!promoSlot) return;
      promoSlot.textContent = 'Скидка 10% на первый заказ по промокоду ЗЕРНО10';
      promoSlot.classList.add('promo');
    }, 1200);
  });
})();
