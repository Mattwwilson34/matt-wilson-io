// Pager and left/right arrow keys for a page of slides
const slides = [...document.querySelectorAll('.slide')];
let current = 0;
let target = null; // the slide a jump is still scrolling to
let settle;

const pager = document.createElement('nav');
pager.className = 'pager';
pager.setAttribute('aria-label', 'Slides');
const button = (text, label, step) => {
  const b = document.createElement('button');
  b.type = 'button';
  b.textContent = text;
  b.setAttribute('aria-label', label);
  b.addEventListener('click', () => go(current + step));
  return b;
};
const prev = button('\u2190', 'Previous slide', -1);
const next = button('\u2192', 'Next slide', 1);
const count = document.createElement('span');
pager.append(prev, count, next);
document.body.appendChild(pager);

function show(i) {
  current = i;
  count.textContent = `${i + 1} / ${slides.length}`;
  prev.disabled = i === 0;
  next.disabled = i === slides.length - 1;
}

function go(i) {
  if (i < 0 || i >= slides.length) return;
  slides[i].scrollIntoView({ block: 'start' });
  target = i;
  show(i);
}

// While a jump is still scrolling, keep showing the slide it is heading for
function track() {
  clearTimeout(settle);
  settle = setTimeout(() => { target = null; update(); }, 150);
  if (target === null) update();
}

function update() {
  const line = window.innerHeight * 0.4;
  let i = slides.findLastIndex((s) => s.getBoundingClientRect().top <= line);
  const atEnd = window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2;
  if (window.scrollY < 2) i = 0;
  else if (atEnd) i = slides.length - 1;
  show(Math.max(i, 0));
}

window.addEventListener('scroll', track, { passive: true });
document.addEventListener('keydown', (e) => {
  if (e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
  if (e.target.closest('.table-wrap')) return;
  if (e.key === 'ArrowRight') go(current + 1);
  else if (e.key === 'ArrowLeft') go(current - 1);
  else return;
  e.preventDefault();
});
update();
