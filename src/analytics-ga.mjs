// Google Analytics 4 for every ogvhs.com site. One property (shared with mixes.ogvhs.com)
// so visits across subdomains roll up together. Callers must check the decline/GPC choice first.
export const GA_MEASUREMENT_ID = 'G-5PPHF63XZ2';
export function loadGoogleAnalytics(id = GA_MEASUREMENT_ID) {
  if (window.gtag || !/^G-[A-Z0-9]{6,12}$/.test(id)) return;
  window.dataLayer = window.dataLayer || [];
  window.gtag = function gtag() { window.dataLayer.push(arguments); };
  window.gtag('js', new Date());
  window.gtag('config', id);
  const script = document.createElement('script');
  script.async = true;
  script.src = 'https://www.googletagmanager.com/gtag/js?id=' + encodeURIComponent(id);
  document.head.appendChild(script);
}
