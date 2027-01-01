import type { ReactNode } from "react";
import { Mail, type Messages } from "./en";

export const fr: Messages = {
  locale: "fr",
  meta: {
    title: "WheelGPT – un bot Twitch pour Trackmania",
    description:
      "WheelGPT est un bot Twitch pour Trackmania : les viewers devinent ton prochain record personnel, demandent la map en cours et grimpent dans un classement mensuel.",
  },

  layout: {
    skip: "Aller au contenu",
    home: "Accueil WheelGPT",
    mainNav: "Menu principal",
    login: "Se connecter avec Twitch",
    language: "Langue",
    footer: (author: ReactNode) => (
      <>Fait pour la communauté Trackmania par {author}. Non affilié à Ubisoft Nadeo ni à Twitch.</>
    ),
    source: "Code source",
    plugin: "Plugin Openplanet",
    api: "API",
    imprint: "Mentions légales",
    privacy: "Confidentialité",
  },

  ui: {
    cancel: "Annuler",
    help: "Plus d'informations",
    offline: "Hors ligne",
    live: "En direct",
    loading: "Chargement…",
    errorTitle: "Ça n'a pas marché.",
    retry: "Réessayer",
    hideToken: "Masquer le token",
    showToken: "Afficher le token",
    hide: "Masquer",
    show: "Afficher",
    copy: "Copier",
    copied: "Copié",
    medals: {
      champion: "champion",
      author: "auteur",
      gold: "or",
      silver: "argent",
      bronze: "bronze",
    },
  },

  periods: {
    allTime: "Depuis toujours",
    thisMonth: "Ce mois-ci",
  },

  landing: {
    title: "Un bot Twitch pour les streams Trackmania",
    showMore: "Afficher plus",
    lede: "Jaaa hello guys! My name is WheelGPT! And especially mothers love me!",
    intro:
      "Je dis à tes viewers sur quelle map tu joues. Ils peuvent deviner ton prochain record personnel et voter pour ton prochain bloc dans l'éditeur de maps. Pour ça, il me faut le plugin Openplanet dans ton jeu.",
    openDashboard: "Ouvrir ton tableau de bord",
    getPlugin: "Télécharger le plugin",
    commandsTitle: "Commandes du chat",
    commandsLede: (format: ReactNode) => (
      <>
        Les temps s'écrivent {format}. Les heures et les minutes sont facultatives, les
        millisecondes non. Une prédiction parfaite rapporte 5 points, la plus proche 1 point.
      </>
    ),
    streamersTitle: "Streamers qui utilisent WheelGPT",
    noStreamers: "Personne n'est encore listé. Tu pourrais être le premier.",
    badges: {
      mod: "Modérateur",
      vip: "VIP",
      sub: "Abonné",
      streamer: "Diffuseur",
    },
    chatLabel: "Exemple de chat Twitch avec WheelGPT",
    chat: {
      needsMs: "(sans ms)",
      format: "hh:mm:ss.xxx (les heures et les minutes sont facultatives)",
      pb: "NOUVEAU RECORD PERSONNEL 47.881",
      thats: "C'est",
      nobody: "Personne n'a trouvé le temps exact, mais @tinytires a proposé 47.850 (-0.031)",
      point: "(+1 point)",
    },
    table: {
      command: "Commande",
      what: "Ce qu'elle fait",
      who: "Qui",
      also: "aussi",
    },
    access: {
      everyone: "tout le monde",
      subscriber: "abonnés",
      vip: "VIP",
      moderator: "modérateurs",
      broadcaster: "diffuseur",
    },
    commands: {
      wheelgpt: "C'est quoi ce bot ?",
      "wgpt-emotes": "Liste les emotes 7TV utilisées par WheelGPT. Ajoute-les à ta chaîne.",
      "wgpt-format": "Explique le format des temps pour les prédictions.",
      guess: "Devine le prochain record personnel du streamer sur la map en cours.",
      "wgpt-leaderboard":
        "Les meilleurs pronostiqueurs du mois ou de tous les temps, ou la position d'un viewer.",
      map: "Affiche la map en cours avec ses médailles et ses liens.",
      myguess: "Affiche ta prédiction actuelle.",
      resetguesses: "Supprime toutes les prédictions en cours.",
      result: "Termine la manche à la main avec le temps final.",
      room: "Affiche le salon serveur dans lequel joue le streamer.",
    },
  },

  channel: {
    title: (name: string) => `Classement de ${name}`,
    scoring: "Une prédiction parfaite rapporte 5 points, la plus proche 1 point.",
    notFoundTitle: "Chaîne introuvable",
    notFound: (name: ReactNode, link: (text: string) => ReactNode) => (
      <>
        {name} n'utilise pas WheelGPT. {link("Voir qui l'utilise.")}
      </>
    ),
    currentMap: "Map en cours",
    driving: (map: ReactNode, author: string) => (
      <>
        En piste sur {map} par {author}
      </>
    ),
    room: "Salon",
    period: "Période",
    olderMonths: "Mois précédents",
    older: "Plus ancien…",
    findViewer: "Chercher un viewer",
    nobodyCalled: (q: string) => `Personne nommé « ${q} » n'a de points sur cette période.`,
    noPointsMonth:
      "Pas encore de points ce mois-ci. Le premier record personnel du mois lance la course.",
    noPoints: "Aucun point sur cette période.",
    viewer: "Viewer",
    points: "Points",
    perfect: "Parfaites",
    pages: "Pages",
    previous: "Précédent",
    next: "Suivant",
    pageOf: (page: number, pages: number) => `Page ${page} sur ${pages}`,
  },

  dashboard: {
    tokenLastUsed: (date: string) => `Utilisé pour la dernière fois le ${date}`,
    tokenUnused: "Pas encore utilisé",
    blockVoteHelp: {
      ready:
        "Active-le dans Openplanet sous Settings > WheelGPT Plugin > Block Vote, puis lance un vote dans l'éditeur de maps.",
      missing_scope:
        "Twitch te demande d'autoriser « Gérer les sondages ». WheelGPT ne s'en sert que pour les votes de blocs.",
      not_affiliate: "Reconnecte-toi une fois que tu l'es.",
    } as Record<string, string>,
    publicBoard: "Classement public",
    loggedOutTitle: "Ton tableau de bord",
    loggedOutLede:
      "Connecte-toi avec ton compte Twitch pour connecter le bot, obtenir ton token de plugin et régler le jeu de prédictions sur ta chaîne.",
    logout: "Se déconnecter",

    devTitle: "Mode dev",
    devIntro:
      "Le serveur n'accepte les données du plugin que lorsque tu es en direct. Passe en direct ici pour tester le plugin sans streamer.",
    endStream: "Terminer le stream",
    goLive: "Passer en direct",

    botTitle: "Bot",
    chatStatus: {
      enabled: "Lit ton chat",
      unknown: "Twitch n'a pas répondu",
      needs_authorization: "Twitch a refusé l'accès à ton chat",
      disabled: "Déconnecté",
      off: "Connecté, mais n'écoute pas le chat",
    },
    eventsubOff: (env: ReactNode) => (
      <>
        Ce serveur ne s'abonne pas aux chats Twitch ({env} est désactivé), donc les commandes du
        chat ne lui parviennent pas. C'est normal en développement local : Twitch ne peut envoyer le
        chat qu'à une adresse https publique.
      </>
    ),
    tryAgainLater: "Réessaie de te connecter dans un instant.",
    needsAuth: (cmd: ReactNode, link: (text: string) => ReactNode) => (
      <>
        {link("Reconnecte-toi")} pour laisser le bot entrer dans ton chat, ou tapes-y {cmd}.
      </>
    ),
    legacyAuth: (link: (text: string) => ReactNode) => (
      <>
        Tu t'es inscrit avant la nouvelle connexion. Le bot continue de fonctionner tant qu'il est
        modérateur de ta chaîne ; {link("reconnecte-toi")} pour passer définitivement au nouveau
        système.
      </>
    ),
    working: "En cours…",
    disconnect: "Déconnecter le bot",
    connect: "Connecter le bot",

    tokenTitle: "Token du plugin",
    tokenIntro: (path: ReactNode) => (
      <>
        Le plugin Openplanet l'utilise pour envoyer ta map, ton salon et tes records personnels.
        Colle-le dans {path} et garde-le pour toi.
      </>
    ),
    tokenPath: "Settings > WheelGPT Plugin > Info > Token",
    newToken: "Ton nouveau token",
    copyNow: "Copie-le maintenant. Il n'est affiché qu'une seule fois.",
    legacyToken: "Ton token de l'ancien site fonctionne encore. Un nouveau token le remplace.",
    confirmNewToken: "Le token actuel cessera de fonctionner. En créer un nouveau ?",
    createNewToken: "Créer un nouveau token",
    createToken: "Créer un token",

    blockVoteTitle: "Block Vote",
    blockVoteIntro:
      "Le chat choisit ton prochain bloc dans l'éditeur de maps avec un sondage Twitch.",
    blockVoteStatus: {
      ready: "Prêt",
      missing_scope: "Il manque l'autorisation de créer des sondages",
      not_affiliate: "Twitch réserve les sondages aux Affiliés et Partenaires",
    } as Record<string, string>,
    blockVoteConnect: "Connecter Block Vote",
    blockVoteReconnect: "Reconnecter",
    blockVoteDisconnect: "Déconnecter Block Vote",

    settingsTitle: "Prédictions",
    delay: "Délai d'annonce",
    seconds: "secondes",
    delayHelp:
      "Attendre ce délai avant d'annoncer un record, pour que le chat ne le voie pas avant ton stream. Règle-le sur le délai de ton stream.",
    minAge: "Ignorer les prédictions de dernière seconde",
    minAgeHelp:
      "Ignorer les prédictions faites ou modifiées moins de ce délai avant le record. Empêche de deviner en te regardant franchir la ligne d'arrivée.",
    listPublic: "Lister ma chaîne sur wheelgpt.dev",
    listPublicHelp: "Ton classement reste accessible par lien dans tous les cas.",
    saving: "Enregistrement…",
    save: "Enregistrer les réglages",
    saved: "Enregistré.",

    deleteTitle: "Supprimer WheelGPT",
    deleteIntro:
      "Retire le bot de ta chaîne et supprime tes réglages, ton token et tes classements. Cette action est irréversible.",
    typeToConfirm: (login: ReactNode) => <>Tape {login} pour confirmer.</>,
    deleteAll: "Tout supprimer",
  },

  admin: {
    id: "ID Twitch",
    liveHelp: "Le prochain événement Twitch ou un redémarrage du serveur annule ce choix.",
    chatStatus: {
      enabled: "Connecté",
      unknown: "Pas de réponse de Twitch",
      needs_authorization: "Accès refusé par Twitch",
      disabled: "Déconnecté",
    } as Record<string, string>,
    title: "Admin",
    search: "Login, nom ou id",
    none: "Aucune chaîne trouvée.",
    channel: "Chaîne",
    stream: "Stream",
    chat: "Bot",
    blockVote: "Block Vote",
    listed: "Listée",
    created: "Depuis",
    actions: "Actions",
    legacy: "Ancienne connexion",
    yes: "Oui",
    no: "Non",
    delete: "Supprimer",
    deleteTitle: (name: string) => `Supprimer ${name} et toutes ses données ?`,
  },

  legal: {
    imprint: () => (
      <>
        <h1>Mentions légales</h1>
        <p>Ce site est exploité par Markus Wieland.</p>
        <p>
          Contact : <Mail />
        </p>
        <p>
          Tout le contenu de ce site est fourni sans aucune garantie. L'auteur décline toute
          responsabilité quant à l'exactitude, l'exhaustivité et l'actualité du contenu.
          L'utilisation du site se fait à tes propres risques.
        </p>
      </>
    ),
    privacy: (dashboard: (text: string) => ReactNode) => (
      <>
        <h1>Confidentialité</h1>

        <h2>Comptes streamer</h2>
        <p>
          Quand tu te connectes sur wheelgpt.dev, nous enregistrons l'identifiant de ta chaîne
          Twitch, ton login, ton nom d'affichage et l'URL de ta photo de profil, ainsi que tes
          réglages. Nous demandons à Twitch une seule autorisation, <code>channel:bot</code>, pour
          que le compte bot WheelGPT puisse lire et écrire dans le chat de ta chaîne. Le jeton
          d'accès que Twitch nous donne lors de la connexion sert une seule fois à savoir qui tu es,
          puis il est supprimé.
        </p>
        <p>
          Uniquement si tu connectes Block Vote sur ton tableau de bord, nous demandons aussi{" "}
          <code>channel:manage:polls</code>, pour que WheelGPT puisse créer des sondages sur ta
          chaîne. Pour cela, nous enregistrons le jeton de rafraîchissement que Twitch nous donne,
          chiffré (AES-GCM), et ne l'utilisons que pour lancer et terminer les sondages Block Vote.
          Si tu déconnectes Block Vote, nous le révoquons chez Twitch et le supprimons ; si tu
          supprimes ton compte, il est supprimé aussi. De chaque vote, nous gardons les noms des
          blocs, le nombre de votes par bloc et le gagnant. Qui a voté pour quoi ne nous est jamais
          transmis.
        </p>
        <p>
          La connexion crée un cookie, <code>wgpt_session</code>, qui te garde connecté jusqu'à 30
          jours. Il est strictement nécessaire et n'est pas utilisé pour le suivi. Ton token de
          plugin est enregistré uniquement sous forme d'empreinte (hash). Ton choix de langue est
          mémorisé dans le stockage local de ton navigateur et ne nous est jamais envoyé.
        </p>

        <h2>Viewers</h2>
        <p>
          Quand tu utilises une commande comme <code>!guess</code>, le bot enregistre ton
          identifiant Twitch, ton nom d'affichage et ta prédiction. Après un record personnel, ta
          prédiction, son résultat et tes points sont conservés pour les classements de la chaîne et
          ton historique de prédictions, qui sont publics sur ce site. Les messages qui ne sont pas
          des commandes ne sont pas enregistrés.
        </p>

        <h2>Journal d'accès</h2>
        <p>
          Nous conservons des journaux de trafic pouvant contenir ton adresse IP et l'agent
          utilisateur de ton navigateur, pour voir comment le site est utilisé et pour empêcher les
          abus. Ils font l'objet d'une rotation régulière et sont généralement conservés 24 heures
          au maximum.
        </p>

        <h2>Supprimer tes données</h2>
        <p>
          Les streamers peuvent supprimer leur chaîne et toutes ses données depuis le{" "}
          {dashboard("tableau de bord")}. Les viewers qui souhaitent faire supprimer leurs
          prédictions peuvent écrire à <Mail /> ou contacter @sowiemarkus sur Discord.
        </p>
      </>
    ),
    notFoundTitle: "Page introuvable",
    notFound: (link: (text: string) => ReactNode) => (
      <>Il n'y a rien à cette adresse. {link("Aller à l'accueil")}</>
    ),
  },
};
