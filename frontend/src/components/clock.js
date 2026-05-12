function formatClock(date) {
  return `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`;
}

export function createClock(element) {
  const update = () => {
    element.textContent = formatClock(new Date());
  };
  update();
  const interval = window.setInterval(update, 30_000);
  return () => window.clearInterval(interval);
}
