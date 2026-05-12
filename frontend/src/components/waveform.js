function scrubHeight(index, count) {
  const position = count <= 1 ? 0 : index / (count - 1);
  const n1 = Math.sin(index * 0.53) * 0.5 + 0.5;
  const n2 = Math.sin(index * 0.19 + 1.8) * 0.5 + 0.5;
  const n3 = Math.sin(index * 1.11 + 0.4) * 0.5 + 0.5;
  const env = 0.36 + 0.64 * Math.sin(position * Math.PI);
  const grain = n1 * 0.48 + n2 * 0.34 + n3 * 0.18;
  return 4 + grain * env * 15;
}

export function createScrubber({ element, duration, onSeek, count = 54 }) {
  const bars = [];
  element.textContent = '';

  for (let index = 0; index < count; index += 1) {
    const bar = document.createElement('span');
    bar.className = 'scrub-bar';
    bar.style.height = `${scrubHeight(index, count)}px`;
    element.appendChild(bar);
    bars.push(bar);
  }

  function seekFromEvent(event) {
    const rect = element.getBoundingClientRect();
    const x = event.clientX ?? event.touches?.[0]?.clientX;
    if (x == null || rect.width === 0) return;
    const progress = Math.max(0, Math.min(1, (x - rect.left) / rect.width));
    onSeek(progress * duration);
  }

  element.addEventListener('pointerdown', (event) => {
    element.setPointerCapture?.(event.pointerId);
    seekFromEvent(event);
  });
  element.addEventListener('pointermove', (event) => {
    if (event.buttons) seekFromEvent(event);
  });
  element.addEventListener('keydown', (event) => {
    const value = Number(element.getAttribute('aria-valuenow')) || 0;
    if (event.key === 'ArrowLeft') {
      event.preventDefault();
      onSeek(value - 5);
    }
    if (event.key === 'ArrowRight') {
      event.preventDefault();
      onSeek(value + 5);
    }
  });

  function update(currentTime) {
    const played = Math.round((currentTime / duration) * count);
    bars.forEach((bar, index) => {
      bar.classList.toggle('played', index < played);
    });
    element.setAttribute('aria-valuenow', String(Math.round(currentTime)));
  }

  return { update };
}

export function createHeaderWave({ canvas, playerEvents }) {
  const ctx = canvas.getContext('2d');
  const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  let width = 0;
  let height = 0;
  let phase = 0;
  let playing = false;
  let raf = 0;

  function resize() {
    const rect = canvas.getBoundingClientRect();
    const dpr = window.devicePixelRatio || 1;
    width = rect.width;
    height = rect.height;
    canvas.width = Math.max(1, Math.floor(width * dpr));
    canvas.height = Math.max(1, Math.floor(height * dpr));
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  }

  function mountainY(index, count, intensity) {
    const position = count <= 1 ? 0 : index / (count - 1);
    const envelope = Math.sin(position * Math.PI);
    const ridge =
      Math.sin(position * Math.PI * 2.15 + 0.45) * 0.46 +
      Math.sin(position * Math.PI * 4.6 + 1.8) * 0.28 +
      Math.sin(position * Math.PI * 8.2 + 0.7) * 0.16;
    const drift =
      Math.sin(position * Math.PI * 3.1 + phase * 1.15) * 0.3 +
      Math.sin(position * Math.PI * 6.4 - phase * 0.72) * 0.18;
    const motion = reduceMotion ? 0 : drift * intensity;
    const ink = 0.52 + ridge * 0.32 + motion;
    const lift = Math.max(0, Math.min(1, ink)) * envelope;
    return height - 5 - lift * height * 0.34;
  }

  function drawInkMountain(points) {
    ctx.beginPath();
    ctx.moveTo(points[0].x, height - 3);
    ctx.lineTo(points[0].x, points[0].y);

    for (let i = 1; i < points.length - 1; i += 1) {
      const current = points[i];
      const next = points[i + 1];
      ctx.quadraticCurveTo(
        current.x,
        current.y,
        (current.x + next.x) / 2,
        (current.y + next.y) / 2,
      );
    }

    const last = points[points.length - 1];
    ctx.lineTo(last.x, last.y);
    ctx.lineTo(last.x, height - 3);
    ctx.closePath();
    ctx.fillStyle = 'rgba(43, 41, 34, 0.18)';
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(points[0].x, points[0].y);
    for (let i = 1; i < points.length - 1; i += 1) {
      const current = points[i];
      const next = points[i + 1];
      ctx.quadraticCurveTo(
        current.x,
        current.y,
        (current.x + next.x) / 2,
        (current.y + next.y) / 2,
      );
    }
    ctx.lineTo(last.x, last.y);
    ctx.strokeStyle = `rgba(43, 41, 34, ${playing ? 0.62 : 0.44})`;
    ctx.lineWidth = 1.35;
    ctx.lineCap = 'round';
    ctx.lineJoin = 'round';
    ctx.stroke();
  }

  function draw() {
    ctx.clearRect(0, 0, width, height);
    const pointCount = Math.max(18, Math.ceil(width / 10));
    const speed = playing ? 0.026 : 0.0035;
    const intensity = playing ? 0.18 : 0.025;
    phase += reduceMotion ? 0 : speed;

    const points = Array.from({ length: pointCount }, (_, index) => ({
      x: (index / (pointCount - 1)) * width,
      y: mountainY(index, pointCount, intensity),
    }));

    drawInkMountain(points);
    raf = requestAnimationFrame(draw);
  }

  resize();
  window.addEventListener('resize', resize);
  playerEvents.addEventListener('player:play', () => { playing = true; });
  playerEvents.addEventListener('player:pause', () => { playing = false; });
  playerEvents.addEventListener('player:ended', () => { playing = false; });
  draw();

  return () => {
    cancelAnimationFrame(raf);
    window.removeEventListener('resize', resize);
  };
}
