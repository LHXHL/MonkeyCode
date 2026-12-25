---
title: "Les agents IA sur les postes des salariés, un angle mort de la sécurité informatique"
seoTitle: "Sécurité des agents IA : qui valide les compétences et connecteurs MCP ? | MonkeyAI"
summary: "Un commercial crée un assistant pour les devis. Avant que toute l’équipe s’en serve, qui vérifie la compétence, les accès au CRM et les modifications à venir ?"
---

Imaginez que vous dirigez le service informatique. Lundi matin, la directrice commerciale vous écrit : « Lin a créé un assistant pour les devis. Toute l’équipe veut s’en servir. Vous pouvez y jeter un œil ? »

Vous demandez le fichier d’installation. Lin n’a installé aucun nouveau logiciel. Il a téléchargé une compétence, relié son agent IA au logiciel de gestion de la clientèle (CRM) et constitué une base de connaissances avec d’anciens devis.

**L’inventaire des logiciels n’a pas changé. L’agent qui rédigeait des textes publicitaires le mois dernier peut désormais consulter des fiches clients et préparer des devis.**

## Que manque-t-il dans l’inventaire des licences ?

Les commerciaux utilisent WorkBuddy, les développeurs Codex et Claude Code. Certains installent aussi OpenCode ou Pi de leur côté. Entre comptes professionnels et abonnements personnels, la liste des licences SaaS de l’entreprise ne dit pas quel modèle a reçu la grille des prix planchers.

[WorkBuddy Enterprise](https://www.workbuddy.cn/enterprise/) propose un audit de sécurité. [Claude Code](https://code.claude.com/docs/en/settings) et [OpenCode](https://opencode.ai/docs/enterprise/) permettent de gérer des paramètres à l’échelle de l’organisation. Mais une politique définie dans un produit ne s’applique pas automatiquement aux autres outils. Il faut vérifier les destinations pour chacun d’eux.

## Qui contrôle une compétence avant son partage ?

Lin a fait ses essais sur un tableau fictif. Ses collègues utiliseront de vrais contrats. [La documentation de WorkBuddy](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Skills-Market) précise qu’une compétence peut transmettre des données à des tiers et recommande d’en vérifier la provenance, les permissions et les scripts. Peut-on demander ce travail à chaque commercial ?

Dans les réglages de sécurité de MonkeyAI, l’administrateur peut autoriser l’ajout et la modification de compétences tout en soumettant leur partage à validation. Lin peut tester sa solution et l’administrateur vérifier les destinataires avant le partage. Si un contrôle s’impose dès le premier essai, les ajouts et modifications peuvent aussi exiger une approbation. La demande présente la liste des fichiers et un aperçu du texte.

La base de connaissances demande un contrôle distinct. Lin peut consulter les prix planchers. Est-ce le cas de tous ses collègues ? Vérifiez les destinataires et leurs droits de lecture ou d’écriture.

## L’accord du salarié suffit-il pour un connecteur MCP ?

Le devis nécessite le produit et la catégorie du client. Si le connecteur demande aussi à exporter tout le répertoire des clients, il faut pouvoir en justifier l’utilité, même si Lin dispose de ce droit.

En soumettant les ajouts et modifications de connecteurs à validation, l’administrateur peut examiner l’adresse du service et le mode d’authentification, puis les rapprocher des autorisations réelles dans le CRM avant de se prononcer.

## Que devient l’assistant une fois approuvé ?

Lin remplace « préparer un brouillon » par « enregistrer le devis dans le CRM » dans les instructions de l’expert. Les collègues ouvrent toujours le même assistant. Un contrôle limité au premier partage laisserait passer cette modification.

Pour les modèles, bases de connaissances, compétences, experts, connecteurs et règles, MonkeyAI distingue l’ajout et la modification du partage. Vous pouvez interdire aux membres d’ajouter des modèles et soumettre les modifications d’experts à validation. L’administrateur compare l’ancienne valeur à la proposition et peut commenter sa décision. L’équipe conserve la version en vigueur jusqu’à l’approbation.

Essayez avec un devis fictif et deux comptes. Une personne soumet la modification, l’autre utilise l’assistant avant et après validation. À quel moment voit-elle la nouvelle version ?

Ces politiques couvrent les ressources de MonkeyAI. Les agents indépendants restent à gérer séparément. À lire aussi : [où vont les données d’un contrat en auto-hébergement ?](../workbuddy-self-hosted-alternative/)
