// =====================================================================
// Moteur d'onglets.
//
// POUR AJOUTER UN ONGLET
//   1. Créer web/js/tabs/mononglet.js qui exporte par défaut :
//        export default {
//          id: 'mononglet',            // unique, sert aussi d'ancre (#mononglet)
//          title: 'Mon onglet',        // texte du bouton
//          mount(container) { ... },   // appelé une seule fois, à la 1re ouverture
//          onShow() { ... },           // (optionnel) appelé à chaque ouverture
//          onHide() { ... },           // (optionnel) appelé quand on quitte l'onglet
//        };
//   2. L'importer ci-dessous et l'ajouter à TABS.
//   3. Si besoin d'un calcul côté Go : ajouter un handler dans cmd/api/ et
//      l'enregistrer dans main.go (mux.HandleFunc("POST /api/...", ...)).
// =====================================================================
import navigation from './tabs/navigation.js';
import maree from './tabs/maree.js';
import navpermis from './tabs/navpermis.js';
import astro from './tabs/astro.js';
import navastro from './tabs/navastro.js';
import meridienne from './tabs/meridienne.js';

if ('serviceWorker' in navigator) {
  navigator.serviceWorker.register('/service-worker.js')
    .catch((error) => console.error('Enregistrement du cache des cartes impossible :', error));
}

const TABS = [
  navigation,
  maree,
  navpermis,
  astro,
  navastro,
  meridienne,
];

const tabsEl = document.getElementById('tabs');
const panelsEl = document.getElementById('panels');
const registry = new Map(); // id -> { tab, button, panel, mounted }
let current = null;

for (const tab of TABS) {
  const button = document.createElement('button');
  button.className = 'tab-btn';
  button.type = 'button';
  button.setAttribute('role', 'tab');
  button.id = `tab-${tab.id}`;
  button.textContent = tab.title;
  button.addEventListener('click', () => { location.hash = tab.id; });
  tabsEl.appendChild(button);

  const panel = document.createElement('section');
  panel.className = 'panel';
  panel.id = `panel-${tab.id}`;
  panel.setAttribute('role', 'tabpanel');
  panel.setAttribute('aria-labelledby', button.id);
  panelsEl.appendChild(panel);

  registry.set(tab.id, { tab, button, panel, mounted: false });
}

function activate(id) {
  const entry = registry.get(id) ?? registry.get(TABS[0].id);
  if (current === entry) return;

  if (current) {
    current.panel.classList.remove('active');
    current.button.setAttribute('aria-selected', 'false');
    current.tab.onHide?.();
  }

  current = entry;
  entry.panel.classList.add('active');
  entry.button.setAttribute('aria-selected', 'true');

  if (!entry.mounted) {
    entry.mounted = true;
    entry.tab.mount(entry.panel);
  }
  // Après l'affichage : permet par exemple à un canvas de se redimensionner.
  entry.tab.onShow?.();
}

window.addEventListener('hashchange', () => activate(location.hash.slice(1)));
activate(location.hash.slice(1));
