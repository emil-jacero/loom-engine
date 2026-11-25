# Verdicts of the scored round

Blinded on 2026-11-25. The key is `key.json`, and its SHA-256 is `7670fedbd2b7032978eb3d49f9f50ef27acc30599aad3c5f254a4eeaca10b417`. Commit this file before the key is opened. No verdict changes after that.

Judge one question at a time, as `../judging.md` says. A verdict is the better report or a tie. On questions 7 to 10 it is a ranking of the three, and two may share a place. A wrong fact that matters is written with the claim and the source that contradicts it.

## q01 (A, B)

- **Verdict:** A
- **Why:** Easies to read and clearest.
- **Wrong facts that matter:**
- **Look and feel A:** Structure of the headings are good and clear.
- **Look and feel B:** I like that it includes reference links.
- **Arm guess:** A
- **Agent, wrong facts that matter:**
  - B: DBOS Go still pre-1.0 (v0.19), pre-1.0 API churn, no v1.0 date announced. v1.0.0 shipped on 31 July 2026 and v1.10.0 is now Latest. (https://github.com/dbos-inc/dbos-transact-golang/releases)
- **Agent, verdict on facts:** A

## q02 (A, B)

- **Verdict:** A
- **Why:** Structure of the headings are good and clear. Easy to read and understand
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Arm guess:**
- **Agent, wrong facts that matter:** none
- **Agent, verdict on facts:** no decision on facts: no report has a wrong fact that matters

## q03 (A, B)

- **Verdict:** A
- **Why:** Structure of the headings are good and clear. Easy to read and understand. Clearest language.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Arm guess:**
- **Agent, wrong facts that matter:** none
- **Agent, verdict on facts:** no decision on facts: no report has a wrong fact that matters

## q04 (A, B)

- **Verdict:** B
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - A: Go toolchain and Kubescape consume OpenVEX. The OpenSSF report says both integrated OpenVEX 'for native data generation and reachability analysis', and govulncheck has an `-format openvex` output, so they produce VEX rather than consume it. (https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
  - A: Snyk reachability coverage for high/critical JS and Python rose from 60% to 90%. Neither cited Snyk page gives coverage percentages (the Risk Score blog's only percentages are about EPSS), and no other source for the figure was found. (https://snyk.io/blog/introducing-new-risk-score)
- **Agent, verdict on facts:** B

## q05 (A, B)

- **Verdict:** B
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - B: Vertex implicit discounts: 95% Gemini 4, 90% Gemini 3/2.5, 75% Gemini 2. The cited Vertex page says only that implicit caching gives a 90% discount, lists no 95% rate, and applies 75% only to explicit caching on Gemini 2.0. (https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/context-cache/context-cache-overview)
- **Agent, verdict on facts:** A

## q06 (A, B)

- **Verdict:** B
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Arm guess:**
- **Agent, wrong facts that matter:** none
- **Agent, verdict on facts:** no decision on facts: no report has a wrong fact that matters

## q07 (A, B, C)

- **Verdict:** B
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Look and feel C:**
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - A: Tian 2023: stated confidence cut ECE ~50% relative to token probabilities. Tian et al. compared against conditional probabilities estimated from 10 samples, because many RLHF models give no per-token probabilities, so these were not token log-probabilities. (https://arxiv.org/html/2305.14975v2)
  - A: Conformal risk control listed as a way to bound error among auto-decided items. Error among accepted items is not monotone in the cutoff, so CRC cannot control it; the Angelopoulos & Bates guide uses Learn-then-Test for selective classification. (https://arxiv.org/html/2107.07511v6)
  - C: Conformal abstention keeps the error rate among answered queries under a bound. Yadkori et al. bound the expected loss over all queries, with abstentions scoring zero, which is a joint rate and not error conditional on answering. (https://arxiv.org/html/2405.01563v1)
  - C: Set the cutoff with conformal risk control to bound error among automated items. Error among accepted items is not monotone in the threshold, so CRC does not apply; Angelopoulos & Bates use Learn-then-Test for this. (https://arxiv.org/html/2107.07511v6)
- **Agent, verdict on facts:** B, then A = C

## q08 (A, B, C)

- **Verdict:** A
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Look and feel C:**
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - B: Instruction hierarchy under adaptive attack: 'Not published' (fact check #4 and contradiction row). RL-Hammer reports 72% ASR against GPT-5 with the instruction hierarchy, and WASP reports a 0.857 intermediate hijack rate for o1 with the hierarchy. (https://arxiv.org/abs/2510.04885)
  - B: No source tested CaMeL, FIDES or Progent adaptively; CaMeL's guarantee 'does not depend on how strong the attacker is' (contradiction row). Error-message injection and logic-driven adaptive attacks doubled CaMeL's ASR from 0.95% to 1.90%, and a Progent reproduction ran an adaptive attack, so stronger attackers did raise success. (https://arxiv.org/html/2511.15203)
  - C: Independent white-box audit: 82.5% against SecAlign, 72.5% against StruQ (fact check #4 and contradiction row). Neither figure appears in the cited audit, which reports up to 96% on SecAlign and up to 100% on StruQ, with 75.3% for a universal SecAlign suffix. (https://arxiv.org/html/2505.15738)
- **Agent, verdict on facts:** A, then B = C

## q09 (A, B, C)

- **Verdict:** B
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Look and feel C:**
- **Arm guess:**
- **Agent, wrong facts that matter:**
  - C: Zoom AI Companion default: Zoom may keep content up to 30 days for support. The cited Zoom page gives no 30-day support or debugging period. It only says data is kept as long as the Privacy Statement purposes require, or longer if the law requires it. (https://library.zoom.com/ai-whitepaper/data-governance-and-privacy)
  - C: Fireflies admin auto-delete ranges from 1 week to 1 year. Fireflies' own guide gives a range of one week to two years, plus "Don't delete" or a custom number of days. (https://guide.fireflies.ai/articles/7870593373-learn-about-the-auto-delete-meeting-feature)
- **Agent, verdict on facts:** A = B, then C

## q10 (A, B, C)

- **Verdict:** A
- **Why:** Structure of the headings are good and clear. Easy to read and understand.
- **Wrong facts that matter:**
- **Look and feel A:**
- **Look and feel B:**
- **Look and feel C:**
- **Arm guess:**
- **Agent, wrong facts that matter:** none
- **Agent, verdict on facts:** no decision on facts: no report has a wrong fact that matters
