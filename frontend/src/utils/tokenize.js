export function tokenizeText(text) {
  if (!text) return [];

  if (text.includes('/')) {
    return text
      .split('/')
      .map((part) => part.trim())
      .filter(Boolean)
      .flatMap((part, index) => {
        const token = { text: part, space: false };
        return index === 0 ? [token] : [{ text: ' ', space: true }, token];
      });
  }

  return text
    .split(/(\s+)/)
    .filter((part) => part.length > 0)
    .map((part) => ({
      text: part,
      space: part.trim().length === 0,
    }));
}
