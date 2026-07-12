const nav = document.getElementById('nav');
window.addEventListener('scroll', () => {
  nav.classList.toggle('scrolled', window.scrollY > 20);
}, { passive: true });

const fiEls = document.querySelectorAll('.fi');
const obs = new IntersectionObserver((entries) => {
  entries.forEach(e => {
    if (e.isIntersecting) {
      e.target.classList.add('in');
      obs.unobserve(e.target);
    }
  });
}, { threshold: 0.08 });
fiEls.forEach(el => obs.observe(el));

// Article table of contents: built from h2s, scroll-spied, wide viewports only
const articleBody = document.querySelector('.article-body');
const headings = articleBody ? [...articleBody.querySelectorAll('h2')] : [];
if (headings.length > 1) {
  const toc = document.createElement('nav');
  toc.className = 'toc';
  toc.setAttribute('aria-label', 'Table of contents');
  const label = document.createElement('div');
  label.className = 'toc-label';
  label.textContent = 'Contents';
  const list = document.createElement('ul');
  const links = new Map();
  headings.forEach((h) => {
    if (!h.id) {
      h.id = h.textContent
        .trim()
        .toLowerCase()
        .replace(/[^a-z0-9\s-]/g, '')
        .trim()
        .replace(/\s+/g, '-');
    }
    const li = document.createElement('li');
    const a = document.createElement('a');
    a.href = `#${h.id}`;
    a.textContent = h.textContent;
    li.appendChild(a);
    list.appendChild(li);
    links.set(h.id, a);
  });
  toc.append(label, list);
  document.body.appendChild(toc);

  let activeLink = null;
  const spy = new IntersectionObserver((entries) => {
    entries.forEach((e) => {
      if (e.isIntersecting) {
        activeLink?.classList.remove('active');
        activeLink = links.get(e.target.id);
        activeLink?.classList.add('active');
      }
    });
  }, { rootMargin: '-80px 0px -75% 0px' });
  headings.forEach((h) => spy.observe(h));
}
