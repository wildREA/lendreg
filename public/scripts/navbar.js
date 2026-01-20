document.addEventListener('DOMContentLoaded', () => {
  const mobileMenuBtn = document.getElementById('mobile-menu-btn');
  const mobileMenu = document.getElementById('mobile-menu');
  const squadDropdown = document.getElementById('squad-dropdown');
  const squadMenu = document.querySelector('.squad-menu');
  const squadButton = squadDropdown?.querySelector('button');

  // Mobile menu toggle
  mobileMenuBtn?.addEventListener('click', () => {
    mobileMenu?.classList.toggle('hidden');
  });

  // Close dropdowns when clicking outside
  document.addEventListener('click', (event) => {
    const target = event.target;
    if (!target?.closest('#header')) {
      mobileMenu?.classList.add('hidden');
    }
  });
});
