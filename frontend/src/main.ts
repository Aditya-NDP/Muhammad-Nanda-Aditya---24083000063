import './style.css'

document.querySelector<HTMLDivElement>('#app')!.innerHTML = `
  <div class="glass-card">
    <h1>Fullstack Magic</h1>
    <p class="subtitle">Go Backend + Vite Frontend + PostgreSQL</p>
    
    <div class="data-display" id="data-container">
      <code id="response-text">Waiting for data...</code>
    </div>
    
    <button class="btn" id="fetch-btn">Fetch Data from Go</button>
  </div>
`

const fetchBtn = document.getElementById('fetch-btn') as HTMLButtonElement
const responseText = document.getElementById('response-text') as HTMLElement

fetchBtn.addEventListener('click', async () => {
  const originalText = fetchBtn.innerHTML;
  fetchBtn.innerHTML = '<span class="loading"></span>';
  fetchBtn.disabled = true;

  try {
    const response = await fetch('/api/data');
    if (!response.ok) throw new Error('Network response was not ok');
    const data = await response.json();
    responseText.textContent = data.message;
    responseText.style.color = '#34d399'; // Reset color on success
  } catch (error) {
    responseText.textContent = \`Error: \${error}\`;
    responseText.style.color = '#f87171'; // Red for error
  } finally {
    fetchBtn.innerHTML = originalText;
    fetchBtn.disabled = false;
  }
})

// Initial health check
fetch('/api/health')
  .then(res => res.json())
  .then(data => console.log('Health check:', data))
  .catch(err => console.error('Health check failed:', err));
