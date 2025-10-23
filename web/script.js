async function fetchNews() {
  try {
    const response = await fetch('/api/news/10');
    const articles = await response.json();

    const newsContainer = document.getElementById('news');
    newsContainer.innerHTML = '';

    articles.forEach(article => {
      const div = document.createElement('div');
      div.className = 'article';

      div.innerHTML = `
        <h2>${article.title}</h2>
        <p>${article.description || ''}</p>
        <p><small>${new Date(article.pub_date).toLocaleString()}</small></p>
        <p><a href="${article.link}" target="_blank">Читать источник</a></p>
      `;

      newsContainer.appendChild(div);
    });

  } catch (err) {
    console.error('Ошибка при получении новостей:', err);
  }
}

// Первоначальная загрузка
fetchNews();

// Автообновление каждые 5 минут
setInterval(fetchNews, 5 * 60 * 1000);
