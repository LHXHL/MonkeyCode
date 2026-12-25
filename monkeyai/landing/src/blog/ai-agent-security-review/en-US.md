---
title: "The AI agent on an employee’s laptop is a security blind spot"
seoTitle: "AI agent security: Who approves skills and MCP connectors? | MonkeyAI"
summary: "A sales rep builds a quoting assistant. Before the team starts using it, who checks the skill, its access to customer records and the changes the rep makes next week?"
---

Imagine you run IT. On Monday the head of sales asks, “Lin built a quoting assistant. Everyone wants to use it. Can you take a look?”

You ask for the installer. There isn’t one. Lin downloaded a skill, connected an existing AI agent to the CRM and turned old quotes into a knowledge base.

**The software inventory hasn’t changed. The agent that wrote sales copy last month can now look up customers and prepare quotes.**

## What does an enterprise subscription leave out?

Sales uses WorkBuddy. Engineering uses Codex and Claude Code. A few developers run OpenCode or Pi on their own. Some sign in with company accounts, others with personal subscriptions. The list of SaaS seats your company pays for won’t tell you which model received the minimum price sheet.

[WorkBuddy Enterprise](https://www.workbuddy.cn/enterprise/) offers security auditing. [Claude Code](https://code.claude.com/docs/en/settings) and [OpenCode](https://opencode.ai/docs/enterprise/) support managed settings. A policy in one product doesn’t automatically apply to an independent tool. Even if IT approved just one model, it still needs to check where each tool sends requests.

## Who reviews a skill before the team shares it?

Lin tried a sample spreadsheet. Colleagues will use real contracts. [WorkBuddy’s guide to skills](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Skills-Market) warns that third-party skills may send inputs to external services and recommends checking the source, permissions and scripts. Can every sales rep do that review?

In MonkeyAI, an administrator can go to **System → Security**, allow members to add or edit skills and require approval for sharing. Lin can experiment with sample data while an admin checks the proposed recipients before sharing. If even a trial needs review, require approval for additions and edits too. The reviewer can see a file list and a preview of the skill text.

Review the knowledge base separately. Lin’s permission to see the lowest acceptable price doesn’t extend to everyone in sales. Check recipients and read or write access before approving a share.

## Is an employee’s consent enough for an MCP connector?

A quote needs a product and a customer tier. What if the connector also requests a bulk export of the customer directory? Lin might have that permission. The assistant has no obvious need for it.

Require review for new or changed connectors. Under **System → Approvals**, compare the service address and authentication changes with the permissions actually granted in the CRM before accepting or rejecting the request.

## What changed after last week’s approval?

Suppose Lin changes the expert’s instructions from “draft a quote” to “write the quote back to the CRM.” Colleagues still open the same assistant. **A review at the time of sharing alone would miss the change.**

MonkeyAI separates adding and editing from sharing for models, knowledge bases, skills, experts, connectors and rules. You can block members from adding models and require approval for expert edits. Reviewers see the previous and proposed values and can leave a note. The team keeps using the existing version until approval.

Try it with a fictional quote and two accounts. Have one person submit a change and the other use the assistant before and after approval. When does the second person see the new behavior?

These policies cover resources in MonkeyAI. Manage independently installed agents separately. For a related test, see [where contract data goes when you self-host](../workbuddy-self-hosted-alternative/).
