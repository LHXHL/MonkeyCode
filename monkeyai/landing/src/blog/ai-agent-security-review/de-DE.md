---
title: "KI-Agenten auf Firmenrechnern: der blinde Fleck der IT-Sicherheit"
seoTitle: "KI-Agenten im Unternehmen: Wer prüft Skills und MCP-Konnektoren? | MonkeyAI"
summary: "Ein Vertriebsmitarbeiter baut einen Angebotsassistenten. Wer prüft den Skill, den Zugriff auf Kundendaten und spätere Änderungen, bevor das ganze Team damit arbeitet?"
---

Stellen Sie sich vor, am Montag ruft die Vertriebsleiterin bei der IT an: „Lin hat einen Angebotsassistenten gebaut. Alle wollen ihn nutzen. Können Sie sich das mal ansehen?“

Auf die Frage nach der Installationsdatei sagt Lin, er habe gar keine neue Software installiert. Er hat einen Skill heruntergeladen, seinen KI-Agenten mit dem CRM verbunden und aus alten Angeboten eine Wissensdatenbank erstellt.

**Das Softwareinventar ist unverändert. Der Agent, der letzten Monat Werbetexte schrieb, kann jetzt Kundendaten abrufen und Angebote erstellen.**

## Was verrät die Liste der Firmenlizenzen nicht?

Der Vertrieb nutzt WorkBuddy, die Entwicklung Codex und Claude Code. Einige arbeiten auch mit OpenCode oder Pi. Wer private Abos und Firmenkonten parallel nutzt, taucht in der SaaS-Lizenzübersicht nur teilweise auf. Welches Modell die Liste der Preisuntergrenzen erhalten hat, bleibt offen.

[WorkBuddy Enterprise](https://www.workbuddy.cn/enterprise/) bietet Sicherheitsprüfungen. [Claude Code](https://code.claude.com/docs/en/settings) und [OpenCode](https://opencode.ai/docs/enterprise/) unterstützen zentrale Vorgaben. Die Richtlinie eines Produkts gilt aber nicht automatisch für ein unabhängig betriebenes Tool. Die IT muss jedes Ziel einzeln prüfen.

## Wer prüft einen Skill vor der Freigabe fürs Team?

Lin hat mit einer Beispieltabelle gerechnet. Die Kollegen werden echte Verträge verwenden. Die [WorkBuddy-Dokumentation](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Skills-Market) weist darauf hin, dass Skills Eingaben an Dritte senden können, und empfiehlt, Herkunft, Berechtigungen und Skripte zu prüfen. Kann das jede Person im Vertrieb leisten?

In den Sicherheitseinstellungen von MonkeyAI können Administratoren das Hinzufügen und Bearbeiten von Skills erlauben, die Weitergabe aber genehmigungspflichtig machen. So kann Lin mit Testdaten arbeiten, während die IT vor der Freigabe den Empfängerkreis prüft. Soll die Prüfung schon vor dem ersten Einsatz erfolgen, können auch neue und geänderte Skills zur Genehmigung vorgelegt werden. Die Dateiliste und eine Vorschau des Skill-Texts helfen dabei.

Für die Wissensdatenbank lohnt sich eine eigene Prüfung. Lin darf frühere Preisuntergrenzen sehen. Darf das ganze Team sie lesen oder sogar ändern?

## Reicht die Zustimmung des Mitarbeiters beim MCP-Konnektor?

Für ein Angebot braucht der Assistent Produkt und Kundenkategorie. Warum verlangt der Konnektor zusätzlich den Export aller Kundenkontakte? Selbst wenn Lin das darf, braucht der Assistent dieses Recht nicht unbedingt.

Bei einer Genehmigungspflicht für neue und geänderte Konnektoren kann die IT Adresse und Anmeldeverfahren im Antrag mit den tatsächlich im CRM gewährten Rechten abgleichen und dann entscheiden.

## Was hat sich seit der letzten Freigabe geändert?

Lin ersetzt in den Anweisungen des Experten „Angebot entwerfen“ durch „Angebot ins CRM schreiben“. Das Team öffnet weiterhin denselben Assistenten. Eine einmalige Prüfung beim Teilen erfasst die Änderung nicht.

MonkeyAI trennt das Hinzufügen und Ändern von der Weitergabe für Modelle, Wissensdatenbanken, Skills, Experten, Konnektoren und Regeln. Sie können etwa neue Modellverbindungen durch Mitarbeiter untersagen und Änderungen an Experten prüfen lassen. Administratoren vergleichen die alte und die beantragte Fassung und können ihre Entscheidung kommentieren. Bis zur Genehmigung gilt die bisherige Version.

Testen Sie das mit einem fiktiven Angebot und zwei Konten: Eine Person reicht die Änderung ein, die andere nutzt den Assistenten vor und nach der Freigabe. Wann ist das neue Verhalten zu sehen?

Diese Vorgaben betreffen Ressourcen in MonkeyAI. Andere Agenten müssen Sie separat verwalten. Lesen Sie auch, [wo Vertragsdaten beim Selbsthosting verarbeitet werden](../workbuddy-self-hosted-alternative/).
