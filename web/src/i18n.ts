import { familiesOf, find, type Piece, type Plan, type Target } from './screens/plan'
import type { Banner, Channel, LabelSource, ReceiptLine, Refusal, Retailer, Scan, ScanStep, SourceKind } from './api/client'

// Every text on screen lives here, in French. Code stays in English (ADR 0006).

const euros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR' })
const roundEuros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', maximumFractionDigits: 0 })
export const decimal = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
const shortDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', timeZone: 'UTC' })
const longDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })
const parisDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', timeZone: 'Europe/Paris' })
const parisTime = new Intl.DateTimeFormat('fr-FR', { hour: '2-digit', minute: '2-digit', timeZone: 'Europe/Paris' })
const parisLongDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Europe/Paris' })
const parisMonth = new Intl.DateTimeFormat('fr-FR', { month: 'short', year: 'numeric', timeZone: 'Europe/Paris' })
const kilos = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 3 })
const month = new Intl.DateTimeFormat('fr-FR', { month: 'short', timeZone: 'UTC' })

const axisDay = new Intl.DateTimeFormat('fr-FR', { day: 'numeric', month: 'short', timeZone: 'UTC' })
const signedMoney = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR', signDisplay: 'always' })
const signedPercent = new Intl.NumberFormat('fr-FR', { style: 'percent', maximumFractionDigits: 1, signDisplay: 'exceptZero' })

const refusals: Record<Refusal, string> = {
  unknown: 'ce libellé n’est plus sur vos tickets.',
  sorted: 'ce libellé vient d’être rangé ou ignoré.',
  name: 'il manque un nom, ou il est trop long.',
  family: 'ce nouveau produit a deux familles différentes dans ce lot.',
}

/** French plural: 0 and 1 are singular. */
export const plural = (n: number, one: string, many: string) => `${n} ${Math.abs(n) < 2 ? one : many}`

export const money = (cents: number) => euros.format(cents / 100)
export const about = (cents: number) => roundEuros.format(cents / 100)
export const day = (iso: string) => shortDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const dayWithYear = (iso: string) => longDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
/** For the axis of a chart: 12 janv. */
export const shortDate = (iso: string) => axisDay.format(new Date(`${iso.slice(0, 10)}T00:00:00Z`))
export const monthLabel = (iso: string) => monthName(iso.slice(0, 7))
export const monthName = (yearMonth: string) => month.format(new Date(`${yearMonth}-01T00:00:00Z`))

/** Shops print departments in capitals, and some print none. The household types its aisles in lower case. */
export const department = (name: string): string => name === '' ? t.pantry.noDepartment : name.charAt(0).toLocaleUpperCase('fr') + name.slice(1).toLocaleLowerCase('fr')

/** A duration in the unit people would use. */
export function duration(days: number): string {
  const n = Math.max(1, Math.round(days))
  if (n < 14) return plural(n, 'jour', 'jours')
  if (n < 60) return `${Math.round(n / 7)} semaines`
  return `${Math.round(n / 30)} mois`
}

/** How often: tous les 5 jours, toutes les 3 semaines. */
export function every(days: number): string {
  const time = duration(days)
  if (time === '1 jour') return 'tous les jours'
  return `${time.endsWith('semaines') ? 'toutes' : 'tous'} les ${time}`
}

/** Names listed as in speech: a, b et c. */
export const enumerate = (names: string[]) => new Intl.ListFormat('fr', { type: 'conjunction' }).format(names)

export const t = {
  appName: 'Pantry Radar',
  menu: {
    title: 'Menu', pantry: 'Placard', list: 'Liste', habits: 'Habitudes', plan: 'Plan',
    admin: 'Administration', collect: 'Chercher les tickets', receipts: 'Tous les tickets',
  },
  loading: 'Chargement',
  splash: { skip: 'Passer l’écran d’ouverture' },
  retry: 'Réessayer',
  offline: 'Impossible de joindre le serveur. Vérifiez la connexion, puis réessayez.',
  actionFailed: 'L’action n’a pas été enregistrée. Réessayez.',
  back: 'Retour',
  login: {
    title: 'Ce qu’il reste dans le placard',
    text: 'Vos tickets de caisse disent ce que vous achetez, et quand il faudra en racheter.',
    signIn: 'Se connecter',
    demoPassword: 'Mot de passe de démonstration',
    demo: 'Ouvrir la démonstration',
    failed: 'La connexion a échoué. Recommencez.',
    refused: 'Ce compte n’est pas autorisé. Ajoutez son adresse à ALLOWED_EMAILS, puis redémarrez le serveur.',
    pending: 'Connexion en cours',
  },
  account: { signOut: 'Se déconnecter', toLight: 'Passer au thème clair', toDark: 'Passer au thème sombre' },
  pantry: {
    allGood: 'Rien ne manque pour l’instant',
    missingLead: 'Bientôt fini :',
    missing: (names: string[], more: number) =>
      more > 0
        ? `${names.join(', ')} et ${plural(more, 'autre', 'autres')}`
        : enumerate(names),
    review: (n: number) => `Vérifier ${plural(n, 'famille', 'familles')}`,
    sort: (n: number) => `Ranger ${plural(n, 'libellé', 'libellés')} de ticket`,
    noDepartment: 'Sans rayon',
    noRhythm: 'rythme inconnu',
    forgotten: 'Plus dans vos habitudes',
    empty: 'Le placard est vide',
    emptyText: 'Collectez vos tickets de caisse depuis Administration, puis rangez leurs libellés : le placard se remplit tout seul.',
    followed: (n: number) => plural(n, 'produit suivi', 'produits suivis'),
    followedIn: (family: string, n: number) => `${family} : ${plural(n, 'produit suivi', 'produits suivis')}`,
    ranOut: 'fini',
    left: (days: number) => duration(days),
    onList: 'sur la liste',
    toBuy: 'à racheter',
  },
  scans: {
    title: 'Collecte des tickets',
    text: 'L’application lit les nouveaux tickets de votre boîte mail, sans rien y modifier.',
    limit: (days: number) => (days === 1 ? 'Limité aux tickets du dernier jour.' : `Limité aux tickets des ${days} derniers jours.`),
    start: 'Chercher les tickets',
    noMailbox: 'Aucune boîte mail n’est configurée. Renseignez IMAP_USER et IMAP_PASSWORD, puis redémarrez le serveur.',
    busy: 'Une collecte est déjà en cours. Ses tickets arriveront tout seuls.',
    unreadableMails: (n: number) => plural(n, 'ticket n’a pas pu être lu', 'tickets n’ont pas pu être lus'),
    history: 'Dernières collectes',
    date: (iso: string) => {
      const at = new Date(iso)
      return `${parisDay.format(at)} à ${parisTime.format(at)}`
    },
    duration: (ms: number) => {
      const seconds = Math.floor(ms / 1000)
      if (seconds < 1) return 'moins d’une seconde'
      if (seconds < 60) return plural(seconds, 'seconde', 'secondes')
      const rest = seconds % 60
      return plural(Math.floor(seconds / 60), 'minute', 'minutes') + (rest ? ` ${plural(rest, 'seconde', 'secondes')}` : '')
    },
    status: { running: 'En cours', done: 'Réussie', incomplete: 'Incomplète', failed: 'Échouée' },
    origin: { app: 'depuis l’application', schedule: 'automatique' },
    /** What the last collection brought, under the button. */
    latest: (s: Scan) => {
      if (s.imported > 0) return plural(s.imported, 'ticket importé', 'tickets importés')
      if (s.reread > 0) return plural(s.reread, 'ticket relu', 'tickets relus')
      return s.status === 'failed' ? 'La dernière collecte a échoué.' : 'Aucun nouveau ticket'
    },
    /** What follows the result in the history. */
    outcome: (s: Scan) => {
      if (s.status === 'running') return ''
      const parts = []
      if (s.imported > 0) parts.push(plural(s.imported, 'ticket importé', 'tickets importés'))
      else if (s.status !== 'failed') parts.push('aucun nouveau ticket')
      if (s.reread > 0) parts.push(plural(s.reread, 'relu', 'relus'))
      if (s.unreadable > 0) parts.push(plural(s.unreadable, 'illisible', 'illisibles'))
      if (s.stillInvalid > 0) parts.push(`${s.stillInvalid} à revoir`)
      return parts.map((p) => `, ${p}`).join('')
    },
    steps: {
      open: 'Ouvrir la boîte mail',
      search: 'Chercher les tickets',
      read: 'Lire les tickets',
      save: 'Enregistrer les achats',
      settle: 'Mettre la liste à jour',
    },
    state: { waiting: 'En attente', running: 'En cours', done: 'Terminée', failed: 'Échec', skipped: 'Non exécutée' },
    /** The counts of a step, or the reason of its failure as received. */
    detail: (name: ScanStep['name'], s: Scan) => {
      const state = s.steps.find((step) => step.name === name)?.state
      if (state === 'failed') return s.error
      const again = [
        s.reread > 0 && plural(s.reread, 'ticket relu', 'tickets relus'),
        s.stillInvalid > 0 && plural(s.stillInvalid, 'ticket n’a pas pu être relu', 'tickets n’ont pas pu être relus'),
      ].filter(Boolean).map((p) => `, ${p}`).join('')
      const read = `${plural(s.read, 'lu', 'lus')}, ${plural(s.unreadable, 'illisible', 'illisibles')}${again}`
      switch (name) {
        case 'open':
          return ''
        case 'search':
          return state === 'running' ? '' : `${plural(s.found, 'ticket trouvé', 'tickets trouvés')}, ${plural(s.new, 'nouveau', 'nouveaux')}`
        case 'read':
          return state === 'running' ? `${s.read + s.unreadable} sur ${s.new}${again}` : read
        case 'save':
          return `${plural(s.imported, 'importé', 'importés')}, ${plural(s.known, 'déjà connu', 'déjà connus')}`
        case 'settle':
          return state === 'running' ? '' : plural(s.removed, 'produit retiré', 'produits retirés')
      }
    },
  },
  receipts: {
    link: 'Tous les tickets',
    linkText: 'Chercher un achat, contrôler et faire relire chaque ticket',
    title: (n: number, cents: number) => `${plural(n, 'ticket', 'tickets')}, ${money(cents)}`,
    since: (iso: string) => `Depuis le ${parisLongDay.format(new Date(iso))}.`,
    setAside: (n: number) => (n > 0 ? `${plural(n, 'ticket invalidé n’est pas compté', 'tickets invalidés ne sont pas comptés')}.` : ''),
    rail: 'Les tickets par date, du plus ancien au plus récent',
    month: (iso: string) => parisMonth.format(new Date(iso)),
    strip: (r: { purchasedAt: string; totalCents: number; lineCount: number; invalidated: boolean }) =>
      `${parisLongDay.format(new Date(r.purchasedAt))}, ${money(r.totalCents)}, ${plural(r.lineCount, 'ligne', 'lignes')}${r.invalidated ? ', invalidé' : ''}`,
    search: 'Chercher un achat',
    searchHint: 'papier toilette, beurre…',
    found: (n: number, cents: number, jars: number) =>
      `${plural(n, 'achat', 'achats')}, ${money(cents)}${jars > 0 ? `, dans ${plural(jars, 'bocal', 'bocaux')}` : ''}`,
    foundNothing: (words: string) => `Aucun achat pour « ${words} ».`,
    places: { unsorted: 'À ranger', ignored: 'Ignorés' },
    foundIn: (n: number, cents: number) => `${plural(n, 'achat', 'achats')}, ${money(cents)}`,
    sortLabel: 'Ranger ce libellé',
    highlight: 'Repérer un rayon',
    noDepartment: 'Aucun',
    spent: (name: string, cents: number) => `${department(name)} : ${money(cents)} en tout`,
    all: 'Du plus récent au plus ancien',
    lines: (n: number) => plural(n, 'ligne', 'lignes'),
    invalidated: 'invalidé',
    empty: 'Aucun ticket pour l’instant',
    emptyText: 'Les tickets apparaîtront ici après la première collecte.',
    collect: 'Aller à la collecte',
    unreadable: 'Mails illisibles',
    readOn: (iso: string, version: number) => {
      const at = new Date(iso)
      return `Lu le ${parisLongDay.format(at)} à ${parisTime.format(at)}, lecteur version ${version}`
    },
    files: { pdf: 'PDF', text: 'Texte', mail: 'Mail' } satisfies Record<SourceKind, string>,
    nothingKept: 'Aucun fichier conservé pour ce mail.',
    downloadFailed: 'Le téléchargement a échoué. Réessayez.',
    one: (iso: string) => `Ticket du ${parisLongDay.format(new Date(iso))}`,
    retailers: { '': 'Enseigne inconnue', u: 'Magasins U', carrefour: 'Carrefour' } satisfies Record<Retailer, string>,
    banners: { '': '', contact: 'Contact', market: 'Market', express: 'Express' } satisfies Record<Banner, string>,
    /** The retailer, with its banner when there is one. */
    shop: (r: { retailer: Retailer; banner?: Banner }) => [t.receipts.retailers[r.retailer], t.receipts.banners[r.banner ?? '']].filter(Boolean).join(' '),
    channels: { '': 'Provenance inconnue', shop_mail: 'Envoyé par l’enseigne', forwarded: 'Transféré par le foyer' } satisfies Record<Channel, string>,
    store: (r: { retailer: Retailer; banner?: Banner; store: string }) => `${t.receipts.shop(r)}, magasin ${r.store}`,
    source: (from: { retailer: Retailer; banner?: Banner; channel: Channel }) => `${t.receipts.shop(from)}. ${t.receipts.channels[from.channel]}.`,
    quantity: (l: ReceiptLine) =>
      l.weightGrams > 0
        ? `${kilos.format(l.weightGrams / 1000)} kg × ${money(l.unitPriceCents)} le kilo`
        : `${l.quantity} × ${money(l.unitPriceCents)}`,
    total: 'Total',
    pieces: (lines: number, pieces: number) => `${plural(lines, 'ligne', 'lignes')}, ${plural(pieces, 'article', 'articles')}`,
    check: 'Contrôle',
    checkText: 'Le texte extrait du PDF, tel que l’application l’a lu.',
    text: 'Texte extrait du PDF',
    noText: 'Le texte n’a pas été conservé. Il le sera à la prochaine lecture de ce ticket.',
    pdf: 'Télécharger le PDF',
    noPdf: 'Aucun PDF n’a été conservé pour ce ticket.',
    capture: 'Capture',
    number: 'Numéro',
    mails: 'Mails d’origine',
    noMail: 'Aucun mail connu pour ce ticket.',
    invalidate: 'Invalider ce ticket',
    again: 'Demander une nouvelle lecture',
    confirmText: 'Ses achats ne compteront plus jusqu’à la prochaine collecte, qui relira le ticket depuis son PDF.',
    confirm: 'Invalider',
    cancel: 'Annuler',
    waiting: 'Ticket invalidé : il ne compte plus.',
    queued: 'La prochaine collecte relira ce ticket.',
    problem: (reason: string) => `La dernière lecture a échoué : ${reason}`,
    kept: 'Le ticket garde sa lecture précédente et compte toujours.',
    notReread: 'relecture échouée',
    rereadAll: 'Relire tous les tickets',
    rereadAllText: 'Chaque ticket sera relu depuis son PDF, puis les nouveaux mails seront collectés. Un ticket qui ne peut pas être relu reste tel quel. Vos rangements et votre liste ne changent pas.',
    rereadAllConfirm: 'Tout relire',
  },
  plan: {
    title: 'Plan du magasin',
    shop: 'Le magasin',
    reserve: 'La réserve',
    free: 'Place libre',
    count: (families: number) => plural(families, 'famille', 'familles'),
    toPlace: (families: number) => `${families} à placer`,
    seeAll: 'Tout voir',
    addAisle: 'Ajouter un rayon',
    find: 'Chercher sur le plan',
    nothing: 'Rien de sélectionné',
    aisles: 'Rayons',
    crates: 'Réserve',
    families: 'Familles',
    products: 'Produits',
    pick: 'Touchez un produit, une famille ou un rayon pour savoir ce que c’est.',
    start: 'Le magasin est vide : tout attend dans la réserve. Glissez une caisse dans le magasin pour créer un premier rayon.',
    readOnly: 'Pour déplacer les produits, ouvrez ce plan sur un écran plus large.',
    family: 'Famille :',
    aisle: 'Rayon :',
    inReserve: 'aucun, dans la réserve',
    holds: (families: number, products: number) => `${plural(families, 'famille', 'familles')}, ${plural(products, 'produit', 'produits')}`,
    open: 'Voir les achats et le prix',
    choose: 'Choisir',
    move: 'Déplacer',
    toFamily: 'Déplacer vers la famille',
    toNewFamily: 'En faire une famille du rayon',
    createFamily: 'Créer la famille',
    toAisle: 'Déplacer vers le rayon',
    toNewAisle: 'Mettre dans un nouveau rayon',
    aisleName: 'Nom du rayon',
    rename: 'Renommer',
    renamed: 'Rayon renommé',
    moveAisle: 'Déplacer le rayon',
    left: 'À gauche',
    right: 'À droite',
    up: 'Plus haut',
    down: 'Plus bas',
    deleteAisle: 'Supprimer ce rayon vide',
    nameFamily: 'Nom de la nouvelle famille',
    nameAisle: 'Nom du nouveau rayon',
    create: 'Créer',
    cancel: 'Annuler',
    undo: 'Annuler',
    undone: 'Déplacement annulé',
    moved: (product: string, family: string) => `« ${product} » est dans la famille « ${family} »`,
    placed: (families: string[], aisle: string) => `${families.length === 1 ? `« ${families[0]} » est` : `${families.length} familles sont`} dans le rayon « ${aisle} »`,
    aisleCreated: (name: string) => `Rayon « ${name} » créé`,
    aisleMoved: (name: string) => `Rayon « ${name} » déplacé`,
    aisleDeleted: (name: string) => `Rayon « ${name} » supprimé`,
    familyTaken: (name: string, aisle: string) => `La famille « ${name} » existe déjà, ${aisle ? `dans le rayon « ${aisle} »` : 'dans la réserve'}.`,
    aisleTaken: (name: string) => `Le rayon « ${name} » existe déjà.`,
    failed: 'Rien n’a été déplacé : l’action a échoué. Réessayez.',
    mapFailed: 'Le plan n’a pas pu être chargé. Rechargez la page pour réessayer.',
    /** What letting go here would do. */
    would: (plan: Plan, piece: Piece, target: Target): string => {
      const { bay, lid, block } = find(plan, piece) ?? {}
      const families = familiesOf(plan, piece)
      const what = lid ? `« ${lid.product.name} »` : bay ? `« ${bay.shelf.item.name} »` : plural(families.length, 'famille', 'familles')
      switch (target.kind) {
        case 'family':
          return `Mettre ${what} dans la famille « ${find(plan, { kind: 'family', id: target.itemId })?.bay?.shelf.item.name ?? ''} »`
        case 'newFamily':
        case 'aisle': {
          const to = find(plan, { kind: 'aisle', id: target.aisleId })?.block
          const name = to?.kind === 'aisle' ? to.aisle.name : ''
          return target.kind === 'aisle' ? `Mettre ${what} dans le rayon « ${name} »` : `Faire de ${what} une nouvelle famille du rayon « ${name} »`
        }
        case 'place':
          return piece.kind === 'aisle' && block?.kind === 'aisle' ? `Déplacer le rayon « ${block.aisle.name} » ici` : `Créer un rayon ici avec ${what}`
      }
    },
    wouldNothing: 'Lâcher ici ne change rien',
  },
  review: {
    title: 'Avant de commander',
    progress: (n: number, total: number) => `${n} sur ${total}`,
    rhythm: (days: number) => `Il en faut ${every(days)} environ.`,
    last: (iso: string) => `Dernier achat le ${day(iso)}.`,
    always: 'Vous en prenez à chaque fois.',
    ranOut: 'Vous avez signalé qu’il n’y en a plus.',
    take: 'J’en prends',
    keep: 'J’en ai encore',
    done: 'C’est vérifié',
    added: (n: number) => (n === 0 ? 'Aucune famille ajoutée à la liste.' : `${plural(n, 'famille ajoutée', 'familles ajoutées')} à la liste.`),
    seeList: 'Voir la liste',
    nothing: 'Rien à vérifier aujourd’hui.',
  },
  list: {
    title: (n: number) => (n === 0 ? 'La liste est vide' : `${plural(n, 'produit', 'produits')} à commander`),
    empty: 'Ajoutez ce qui manque, ou vérifiez le placard avant de commander.',
    placeholder: 'Il n’y a plus de…',
    add: 'Ajouter',
    remove: (name: string) => `Retirer ${name}`,
    copy: 'Copier la liste',
    copied: 'Liste copiée',
    line: (name: string, product: string) => (product && product !== name ? `${name} (${product})` : name),
    hint: 'Cochez au fur et à mesure de la commande. Le ticket videra la liste.',
  },
  habits: {
    title: 'Vos habitudes',
    summary: (trips: number, cents: number) => `Vous faites les courses ${decimal.format(trips)} fois par mois, pour ${about(cents)} en moyenne.`,
    since: (iso: string, n: number) => `D’après ${plural(n, 'ticket', 'tickets')} depuis le ${dayWithYear(iso)}.`,
    months: 'Dépenses par mois',
    spending: 'Où part l’argent, sur 90 jours',
    total: (cents: number) => `${about(cents)} au total, par rayon puis par famille`,
    otherPlaces: (n: number) => (n < 2 ? 'Autre rayon' : `Autres rayons (${n})`),
    unsorted: 'Libellés à ranger',
    ignored: 'Libellés ignorés',
    families: 'Vos familles de produits',
    empty: 'Les habitudes apparaîtront avec les premiers tickets.',
  },
  item: {
    /** Above the name of the family. The place is not known at first. */
    level: (place: string | undefined) => place === undefined ? 'Famille' : place === '' ? 'Famille sans rayon' : `Famille du rayon ${department(place)}`,
    rhythm: (days: number) => `Il en faut ${every(days)} environ`,
    unknown: 'Pas encore assez d’achats pour connaître le rythme',
    faster: 'Le rythme s’accélère depuis quelques achats.',
    slower: 'Le rythme ralentit depuis quelques achats.',
    purchases: 'Achats des douze derniers mois',
    /** Counted in packs of a product when its name is given. */
    quantity: (n: number, product: string) => product ? `${decimal.format(n)} × ${product}` : `${decimal.format(n)} ${n < 2 ? 'acheté' : 'achetés'}`,
    sincePrevious: (days: number) => `${plural(days, 'jour', 'jours')} après le précédent`,
    purchasesTotal: (days: number, quantity: number, product: string) => `${plural(days, 'jour d’achat', 'jours d’achat')}, ${product ? 'soit ' : ''}${t.item.quantity(quantity, product)}`,
    noPurchase: (last: string) => `Aucun achat depuis un an. Le dernier date du ${dayWithYear(last)}.`,
    detail: 'Voir le détail',
    chartFailed: 'Le graphique n’a pas pu être chargé. Rechargez la page pour réessayer.',
    price: 'Prix',
    priceOf: (cents: number, perKilo: boolean) => `${money(cents)}${perKilo ? ' au kilo' : ''}`,
    sinceLastPrice: (from: number, to: number) => {
      if (from === to) return 'même prix que le précédent'
      return `${signedMoney.format((to - from) / 100)}${from > 0 ? ` (${signedPercent.format((to - from) / from)})` : ''} depuis le précédent`
    },
    perKilo: 'au kilo',
    priceChange: (from: number, to: number, since: string) => {
      if (from === to) return `${money(to)}, stable depuis le ${dayWithYear(since)}`
      const change = Math.round(((to - from) / from) * 100)
      return `${money(to)}, soit ${change > 0 ? '+' : ''}${change} % depuis le ${dayWithYear(since)}`
    },
    boughtOnce: (cents: number, on: string) => `${money(cents)}, acheté une seule fois, le ${dayWithYear(on)}`,
    toOrder: 'Produit à recommander',
    ranOut: 'Il n’y en a plus',
    elsewhere: 'Acheté ailleurs',
    kind: 'Quand proposer cette famille',
    kinds: { cyclic: 'Quand il en manque', always: 'À chaque fois', occasional: 'Jamais' },
    name: 'Nom de la famille',
    manualDays: 'Durée du produit habituel, en jours',
    save: 'Enregistrer',
    saved: 'Enregistré',
    products: 'Produits de cette famille',
    labels: 'Libellés sur vos tickets :',
    productShown: 'Achats et prix du produit',
    source: (s: LabelSource) => `${t.receipts.retailers[s.retailer]}, ${plural(s.count, 'achat', 'achats')}, dernier ticket le ${dayWithYear(s.at)}`,
    redoText: '« Refaire » renvoie les libellés au rangement. Vos tickets ne changent pas.',
  },
  sort: {
    title: 'Ranger les libellés',
    text: 'Le produit garde sa marque et sa quantité, pour suivre son prix. La famille dit ce qui manque au placard.',
    seen: (n: number, dept: string) => `Acheté ${n} fois, ${dept ? `rayon ${department(dept)}` : 'sans rayon'}`,
    seenAt: (retailers: Retailer[]) => enumerate(retailers.map((r) => t.receipts.retailers[r])),
    product: 'Produit',
    productPlaceholder: 'beurre doux 250g',
    family: 'Famille',
    familyPlaceholder: 'beurre',
    toCheck: (words: string[]) => `À vérifier, peut-être abrégé : ${enumerate(words)}`,
    joins: 'Ce libellé rejoindra un produit déjà suivi, dans sa famille.',
    creates: 'Un nouveau produit sera créé.',
    similar: 'Déjà suivis',
    more: (n: number) => `et ${plural(n, 'autre', 'autres')}`,
    assign: 'Ranger',
    ignore: 'Ignorer',
    done: 'Tous les libellés sont rangés',
    batchText: 'Décochez ce qui ne va pas, ou touchez un nom pour le corriger.',
    batch: (n: number) => (n === 0 ? 'Aucun produit coché' : `Ranger ${n < 2 ? 'ce produit' : `ces ${n} produits`}`),
    tick: (product: string) => `Ranger ${product}`,
    edit: (label: string) => `Corriger les noms de ${label}`,
    newProduct: 'nouveau',
    newFamily: 'nouvelle',
    oneByOne: 'Ranger un par un',
    byBatch: 'Ranger par lot',
    sorted: (n: number) => plural(n, 'libellé rangé', 'libellés rangés'),
    setAside: 'Libellé ignoré',
    undo: 'Annuler',
    refused: (label: string, why: Refusal) => `Rien n’a été rangé. ${label}\u00a0: ${refusals[why]}`,
    left: (n: number) => plural(n, 'libellé restant', 'libellés restants'),
    ignored: 'Libellés ignorés',
    redo: 'Refaire',
    redoLabel: (label: string) => `Refaire le nom de ${label}`,
  },
}
