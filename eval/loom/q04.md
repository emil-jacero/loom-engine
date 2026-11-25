# Deployment-specific CVE severity scoring: reachability, EPSS, VEX, accuracy, AI, and OpenSSF's role

## Summary

Tools adjust a CVE's generic severity using three kinds of context:

- **Reachability:** whether vulnerable code can run, found by static call graphs or runtime "in use" data.
- **Exploitation likelihood:** FIRST's EPSS probability and CISA's KEV catalog of exploited CVEs.
- **VEX statements:** Vulnerability Exploitability eXchange documents that declare a product affected or not.

OpenSSF supplies formats and guidance, not a scorer. It hosts OpenVEX (still draft v0.2.0) and the OSV schema, whose severity field has no EPSS or KEV type. Its 2026 guide warns that AI severity estimates need human review.

Function-level reachability exists in open-source tools for Go and, experimentally, Rust. Commercial vendors claim 90–99% noise reduction, but no independent study verifies them. Independent studies agree most flagged dependency CVEs are not exploitable. Yet tools disagree widely, and studies of EPSS accuracy conflict. On small 2026 benchmarks, LLM agents reach about 80% F1 on affected/not-affected decisions.

## How the context signals are meant to combine

**EPSS** (Exploit Prediction Scoring System) is published by FIRST.
- **Inputs:** about 2,850 features per CVE per day, covering exploit code, chatter, CVSS sub-metrics, vendor and age ([FIRST](https://www.first.org/epss/how-it-works)).
- **Updates:** scores are republished daily. The model is retrained about once a year, when performance drifts ([FIRST FAQ](https://www.first.org/epss/faq)).
- **v5:** EPSS v5 went live on 15 June 2026. Empirical Security, which maintains it, reports that its own unnamed metric rose from 0.514 to 0.633, a "23% improvement" ([Empirical Security](https://research.empiricalsecurity.com/research/epss-v5-is-here)).
- **Reproducibility:** the training data cannot be released because partner telemetry is under agreements that bar redistribution ([FIRST FAQ](https://www.first.org/epss/faq)).

**Using EPSS for one deployment.** FIRST states that EPSS describes the whole population of CVEs, not one organization. Its guidance on deployment use ([FIRST](https://www.first.org/epss/using-epss)):
- Combine EPSS with local presence, reachability and consequence.
- Let a KEV listing override a low EPSS score.
- Do not multiply EPSS by CVSS.

**CVSS v4.0** lets the consumer set two kinds of local metrics ([FIRST](https://www.first.org/cvss/v4.0/specification-document)):
- **Exploit Maturity:** if left undefined, it defaults to the worst case, "Attacked".
- **Environmental metrics:** security requirements plus modified base metrics that record local mitigations.

**SSVC** (Stakeholder-Specific Vulnerability Categorization) is a decision tree.
- CISA's tree returns Track, Track*, Attend or Act. Mission prevalence and public well-being impact are supplied by the organization ([CISA](https://www.cisa.gov/stakeholder-specific-vulnerability-categorization-ssvc)).
- CISA's Vulnrichment feed adds Exploitation, Automatable and Technical Impact values, plus KEV data, to the CVEs it analyzes ([Vulnrichment](https://github.com/cisagov/vulnrichment)).
- BOD 26-04 (10 June 2026) replaced the KEV directive BOD 22-01. It sets remediation timelines from Asset Exposure, KEV Status, Exploit Automation and Technical Impact ([CISA](https://www.cisa.gov/news-events/directives/bod-26-04-prioritizing-security-updates-based-risk)).
- KEV entries require reliable evidence of active exploitation. Proofs of concept do not count ([CISA](https://www.cisa.gov/known-exploited-vulnerabilities)).

**VEX formats:**
- **OpenVEX v0.2.0** has four statuses: not_affected, affected, fixed and under_investigation. Five justifications are allowed, including vulnerable_code_not_in_execute_path ([spec](https://github.com/openvex/spec/blob/main/OPENVEX-SPEC.md)).
- **CSAF 2.1** became an OASIS Committee Specification on 9 November 2026 ([OASIS](https://docs.oasis-open.org/csaf/csaf/v2.1/csaf-v2.1.html)). It has nine product-status lists and the same five justifications as flags. It can carry EPSS, SSVC and CVSS v4 per product, and it adds an "AI Usage" note.
- **CycloneDX 1.7** can mark a component "excluded", meaning not reachable at runtime, and can record call-stack evidence ([CycloneDX](https://cyclonedx.org/docs/1.7/json/)).

## What OpenSSF has built

**OpenVEX** is still a draft ([spec](https://github.com/openvex/spec)).
- vexctl v0.4.4 was released on 16 June 2026 ([releases](https://github.com/openvex/vexctl/releases)).
- vexctl computes no reachability. It replays human-written VEX statements in time order and filters only SARIF scanner output ([vexctl](https://github.com/openvex/vexctl)).
- The named adopters are Chainguard and Isovalent, in a 2023 Chainguard blog post ([Chainguard](https://www.chainguard.dev/unchained/making-vulnerability-data-better-for-machines-and-humans-with-openvex-how-isovalent-and-chainguard-use-openvex)).
- OpenVEX is maintained by the sandbox SBOM & VEX Working Group, which spans CSAF, CycloneDX, OpenVEX and SPDX ([WG](https://github.com/ossf/wg-sbom-vex)).
- The graduated Vulnerability Disclosures WG lists an OpenVEX SIG and the OSV schema ([WG](https://github.com/ossf/wg-vulnerability-disclosures)).

**OSV schema** version 1.9.2 (13 October 2026) is labelled stable ([schema](https://ossf.github.io/osv-schema/)).
- Severity types are limited to CVSS v2, v3, v4 and Ubuntu priority. Only the Ubuntu type already folds in context such as active exploitation and configuration.
- A 2023 proposal to add EPSS is still open. A maintainer argued that EPSS, being CVE-keyed and single-source, may not fit OSV's federated model ([issue #144](https://github.com/ossf/osv-schema/issues/144)).

**OSV-Scanner** lives in a Google-owned repository and uses the OSV schema.
- **Call analysis:** on by default for Go, via govulncheck. Rust analysis is opt-in and experimental: it reads DWARF debug data from a compiled binary. No other languages are listed ([docs](https://google.github.io/osv-scanner/usage/scan-source#call-analysis)).
- **Output:** results are split into called and "Uncalled vulnerabilities". OpenVEX is not among the listed output formats ([output](https://google.github.io/osv-scanner/output/)).
- **Severity:** v2.7.1 (9 November 2026) prefers an ecosystem's own priority, such as Ubuntu's, in table output ([releases](https://github.com/google/osv-scanner/releases)).
- **KEV:** there is no KEV flag. A December 2025 request was answered that KEV enrichment is best added during data conversion ([discussion](https://github.com/google/osv-scanner/discussions/2397)).

**Scorecard's Vulnerabilities check** flags open OSV vulnerabilities. Its only deployment context is an `osv-scanner.toml` ignore file ([checks](https://github.com/ossf/scorecard/blob/main/docs/checks.md)).

**GUAC** is incubating. It ingests OSV, OpenVEX and CSAF VEX data. An open issue reports false-positive CVEs from its OSV certifier ([issue](https://github.com/guacsec/guac/issues/2496)).

**AI work.** On 20 October 2026, OpenSSF's Best Practices and AI/ML working groups released "Finding and Fixing Software Vulnerabilities Using AI" ([guide](https://best.openssf.org/Finding-and-Fixing-Vulnerabilities-Using-AI/triage.html)).
- It warns that AI severity estimates are often too high and too low, and need human review.
- It recommends asking the model evidence questions first: reachability, attacker control, preconditions and authentication.
- A free course, LFD126, followed on 24 November 2026 ([LF](https://training.linuxfoundation.org/blog/just-launched-finding-and-fixing-vulnerabilities-using-ai-lfd126/)).
- The AI/ML WG's Cyber Reasoning Systems SIG targets finding and patching bugs, not scoring known CVEs ([WG](https://github.com/ossf/ai-ml-security)).

**Accuracy.** OpenSSF publishes no precision, recall or false-positive data for any of these tools.

## Open-source scanners compared

| Tool | Reachability | EPSS / KEV | VEX | Version | Accuracy evidence |
|---|---|---|---|---|---|
| [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) | Function-level, Go source or binary | None found | Emits OpenVEX | v1.10.0 (17 Nov 2026) | Low precision on VEX-Bench; finished 19 of 30 Go cases ([VEX-Bench](https://arxiv.org/html/2609.08040)) |
| [OSV-Scanner](https://google.github.io/osv-scanner/usage/scan-source) | Function-level Go; experimental Rust | None native | No OpenVEX output listed | v2.7.1 | 33.3% accuracy, 40.5% F1 ([VEX-Bench](https://arxiv.org/html/2609.08040v1)) |
| [Grype](https://oss.anchore.com/docs/guides/vulnerability/interpreting-results/) | None | 0–100 RISK from CVSS + EPSS; KEV = max threat; weights unpublished | Reads OpenVEX, CSAF VEX ([docs](https://oss.anchore.com/docs/guides/vulnerability/filter-results/)) | 0.119.0 (CLI docs) | Vendor F1 for matching only ([Anchore 2022](https://anchore.com/blog/measuring-vulnerability-scanner-quality-with-grype-and-yardstick/)) |
| [Trivy](https://trivy.dev/docs/latest/supply-chain/vex/repo/) | None ("no code graph analysis") | Not in docs; open request ([discussion](https://github.com/aquasecurity/trivy/discussions/10840)) | Reads CycloneDX, OpenVEX, CSAF; experimental | v0.76.2 (5 Nov 2026) | None |
| [Dependency-Track](https://dependencytrack.org/news/dependency-track-5-1/) | None found | Ranks by CVSS, EPSS, KEV (CISA, ENISA, VulnCheck) | CycloneDX in/out ([docs](https://dependencytrack.github.io/docs/next/concepts/vex/)) | 5.1.0 (31 Aug 2026) | None |
| [dep-scan](https://depscan.readthedocs.io/concepts/reachability-model/) / [cdxgen](https://github.com/cdxgen/cdxgen/releases) | Package-level, 7 ecosystems | Not found | Emits CSAF VEX from reachability | cdxgen v13.8.0 (14 Nov 2026) | None |
| [Eclipse Steady](https://github.com/eclipse-steady/steady) | Method-level Java, static + test traces | — | — | 3.2.5; database coverage thin after 2021 | Precision 0.70, recall 0.24 ([Savant](https://arxiv.org/html/2506.17798v1)) |
| [Kubescape](https://kubescape.io/docs/operator/generating-vex/) | Runtime, package loaded in memory | — | Emits OpenVEX; experimental | — | Own nginx demo: 58 affected, 338 not |

How dep-scan turns reachability into VEX:
- Reached packages become known_affected.
- Packages present but not reached become known_not_affected, justified as vulnerable_code_not_in_execute_path.
- Packages with no reachability data become under_investigation.

Known weaknesses of these approaches:
- **govulncheck** can give false positives on function-pointer calls and false negatives on calls through reflection ([docs](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)).
- **Function-level tools** depend on curated data naming the vulnerable functions. Chainguard found patch links missing from 63% of GHSA reports in 2023 ([Chainguard](https://www.chainguard.dev/unchained/stemming-the-tide-of-false-positive-vulnerabilities)).

## Commercial products compared

All figures below are vendor claims.

| Product | Reachability | Score and inputs | EPSS / KEV | Claimed reduction |
|---|---|---|---|---|
| [Snyk](https://docs.snyk.io/manage-risk/prioritize-issues-for-fixing/risk-score) | Static function-level, with AI; Java, JS/TS, Python GA ([docs](https://docs.snyk.io/scan-fix-and-prevent/fix/prioritize-issues-for-fixing/reachability-analysis)) | Risk Score 0–1,000 (Early Access) | EPSS, daily | None published |
| [Endor Labs](https://www.endorlabs.com/learn/how-to-use-reachability-to-reduce-vulnerability-alerts) | Static function-level | — | EPSS | 90.5% unreachable; ~92%; ~98% with EPSS (Oct 2026) |
| [Semgrep Supply Chain](https://semgrep.dev/products/semgrep-supply-chain/) | Dataflow | — | EPSS daily ([2024](https://semgrep.dev/blog/2024/epss-and-supply-chain/)) | Up to 98%; 99% with EPSS |
| [Socket](https://docs.socket.dev/docs/reachability-analysis) | Package, precomputed, or full-app function-level | — | — | Up to 35% / 80% / 90% |
| [JFrog](https://docs.jfrog.com/security/docs/contextual-analysis-of-cves-1) | Reachability plus config, flags, OS checks | ML severity for CVEs without CVSS | — | 78% of top-10 CVEs not applicable ([2022](https://jfrog.com/blog/turns-out-78-of-reported-cves-on-top-dockerhub-images-are-not-really-exploitable/)) |
| [GitHub Dependabot](https://github.blog/changelog/2026-10-28-prioritize-dependabot-alerts-with-reachability-analysis/) | CodeQL function-level, JS/TS, preview (Oct 2026) | — | EPSS GA ([Feb 2025](https://github.blog/changelog/2025-02-19-dependabot-helps-users-focus-on-the-most-important-alerts-by-including-epss-scores-that-indicate-likelihood-of-exploitation-now-generally-available/)) | None |
| [Wiz](https://www.wiz.io/blog/aspm-ai-era-pt-2-prioritize-appsec-risk) | Runtime "in use" | Attack-path "toxic combinations"; no numeric score | EPSS, KEV | — |
| [Sysdig](https://www.sysdig.com/blog/smarter-vulnerability-management-with-in-use-prioritization) | Runtime in-use | — | Unconfirmed | Over 95% "in some cases" |
| [Aqua](https://www.aquasec.com/products/vulnerability-management/) | Runtime signals | — | EPSS, KEV | 90% less resource time |
| [Tenable VPR](https://www.tenable.com/blog/enhancements-to-tenable-vpr-and-how-it-compares-to-other-prioritization) | None stated | CVSS impact + Random Forest threat model | Compared with EPSS | Own test: 67% vs EPSS 6% efficiency |
| [Qualys TruRisk](https://docs.qualys.com/en/csam/latest/inventory/trurisk_score.htm) | None stated | 0–1,000 asset score from QDS, threat intel, asset criticality | KEV; EPSS per blog | Up to 85% fewer than CVSS |
| [Chainguard](https://www.chainguard.dev/docs/chainguard/containers/concepts/zerocve) | None; minimal images | No score | — | — |

Notes on the table:
- Tenable concedes its own test is biased because the same exploitation labels trained the model.
- Chainguard publishes per-package advisories and an OpenVEX feed. Endor Labs generates VEX ([pricing](https://www.endorlabs.com/pricing)).

Public pricing:
- **Snyk:** Free, and Team from $25/month. Enterprise is credit-based ([Snyk](https://snyk.io/plans/)).
- **Semgrep Supply Chain:** free up to 10 contributors, then $30/month per contributor ([Semgrep](https://semgrep.dev/pricing/)).
- **GitHub reachability:** free on Enterprise Cloud during the preview.

## How accurate it is

**EPSS: the evidence conflicts.**
- **Negative, peer-reviewed:** Koscinski et al. (CCS 2025) looked at all 1,226 KEV CVEs. Only 19.9% had an EPSS score above 0.5 before being listed, and 22.4% had no EPSS score at all. CVSS, SSVC, EPSS and Microsoft's index agreed very little on 600 Patch Tuesday CVEs ([paper](https://arxiv.org/html/2508.13644v1)).
- **Negative, not peer-reviewed:** Parla (2024) found that over two-thirds of 250 new KEV entries scored below 0.36 just before listing ([paper](https://arxiv.org/html/2411.02618v1)).
- **Positive, not peer-reviewed:** Paul (June 2026) used time-matched scores on 134,821 CVEs. EPSS's MCC (a balanced correlation measure) rose from 0.49 to 0.92 between 2021 and 2024, while CVSS stayed at 0.04–0.07. Paul argues that using current-day scores on past CVEs ("look-ahead bias") distorts results ([paper](https://ieee-dataport.org/documents/how-good-epss-really-five-year-empirical-evaluation-correcting-look-ahead-bias)).
- **Positive, FIRST co-authored:** a 2024 FIRST/Cyentia report found 93% coverage versus 37% for CVSS at equal effort. It uses EPSS partners' own telemetry as ground truth ([Cyentia](https://www.cyentia.com/publication/epss-study/)).
- **NIST** says EPSS "has known inaccurate values" and KEV may be incomplete ([CSWP 41](https://csrc.nist.gov/pubs/cswp/41/likely-exploited-vulnerabilities-a-proposed-metric/final)).

The peer-reviewed result is the most negative. The positive results use different ground truth and score timing. Neither side is clearly settled.

**Reachability.** Independent studies agree that most alerts are not exploitable:
- Fewer than 1% of about 3M Maven packages reach vulnerable dependency code ([SANER 2023](https://arxiv.org/abs/2301.07972)).
- Grype and Trivy showed a 92.0% false-positive rate in a small manual sample of 113 findings, and call analysis removed 61.9% of the false alarms ([CODASPY 2026](https://arxiv.org/html/2511.20313v2)).

But current tools catch only part of this:
- In VEX-Bench (75 expert-labelled cases, 2026), only 29.3% of flagged cases were truly affected. Reachability tools still had low precision. 70% of their false positives were cases labelled code_not_reachable ([VEX-Bench](https://arxiv.org/html/2609.08040)).

Tools also disagree with each other and miss some exposures:
- Nine SCA tools reported between 17 and 332 vulnerable dependencies on the same Maven project ([ESEM 2021](https://arxiv.org/abs/2108.12078)).
- Seven VEX-producing tools agreed at best 69% (Trivy–Grype) ([KTH 2026](https://arxiv.org/html/2503.14388v2)).
- Vulnerable code cloned or shaded into other Maven artifacts is often missed ([Dietrich et al.](https://arxiv.org/abs/2306.05534)).

**Commercial claims.** No independent benchmark of any commercial engine was found. The one head-to-head SCA benchmark, by Doyensec, was requested by Semgrep, one of the tools compared ([Doyensec](https://blog.doyensec.com/2024/03/14/supplychain.html)).

## How AI is used, and how well it works

**In products** (no published accuracy for any of these):
- **Snyk** uses DeepCode AI and NLP to rank likely root-cause functions, validated by experts ([Snyk](https://docs.snyk.io/scan-fix-and-prevent/fix/prioritize-issues-for-fixing/reachability-analysis)).
- **Socket** offers opt-in AI-written vulnerable-function specifications. Socket says these carry a slightly higher risk of error ([Socket](https://docs.socket.dev/docs/reachability-analysis)).
- **Wiz's Green Agent** recommends severity changes. Its only evidence is customer anecdotes ([Wiz](https://www.wiz.io/blog/green-agent-agentic-remediation)).
- **Tenable** uses generative AI on news articles as one VPR input.
- **Endor Labs** describes its reachability as static analysis. It attaches VEX reports to its fixes ([Endor](https://www.endorlabs.com/use-case/sca-with-reachability)).

**In research:**
- **VEX decisions:** agents reached 81.6% (Claude Opus 4.6) and 79.9% (GPT-5.5) F1 on affected/not-affected. Only GPT-5.5 passed 70% macro-F1 on choosing the justification. The best setup cost $1.08 per case ([VEX-Bench](https://arxiv.org/html/2609.08040v1)).
- **Exploitability on C/C++ (SCARVA):** single agents reached 0.556–0.667 balanced accuracy, and a judge panel reached 0.819. Agents fabricated evidence and faked proofs of concept ([SCARVA](https://arxiv.org/html/2611.26131v1)).
- **CVSS prediction:** a fine-tuned 3.8B model matched the full official vector for 48.8% of 2024 CVEs ([Dixit et al.](https://arxiv.org/abs/2610.24297)). Different LLMs misclassify the same CVEs. Putting the CVE ID in the prompt lets a model look the answer up instead of classifying ([Jafarikhah et al.](https://arxiv.org/html/2512.06781v1)).
- **SSVC:** all four models tested over-predicted risk against Vulnrichment labels ([Al Haddad et al.](https://arxiv.org/html/2510.18508v1)).
- **Exploitation prediction:** LLMs covered far fewer exploited CVEs than EPSS at equal effort. The benchmark comes from a vendor of a competing model ([Empirical Security](https://research.empiricalsecurity.com/research/benchmarking-llms)).
- **Finding vulnerable functions:** an LLM raised precision from 0.22 to 0.60 while recall fell from 0.90 to 0.74 ([Chainguard](https://www.chainguard.dev/de-DE/unchained/pairing-security-advisories-with-vulnerable-functions-using-llms)).

**OpenSSF's advice:** use separate agents for finding and for validating. A single agent doing both "often convinces itself to dismiss actual vulnerabilities" ([OpenSSF](https://openssf.org/blog/2026/10/20/new-openssf-guide-finding-and-fixing-vulnerabilities-using-ai/)).

## What is uncertain

- **Reachability accuracy:** no independent precision or recall exists for OSV-Scanner call analysis, dep-scan, Kubescape, runtime "in use" methods, or any commercial engine. Every noise-reduction percentage above is a vendor claim with an undisclosed baseline.
- **EPSS:** whether EPSS predicts exploitation well is unsettled. Studies differ in ground truth, score timing and model version. FIRST publishes no numeric v5 performance figures, and no independent v5 evaluation was found.
- **VEX correctness:** no audit was found of whether vendors' published not_affected statements are correct.
- **AI benchmarks:** they are small (75 and 54 cases), are unreviewed preprints, and VEX-Bench has Red Hat co-authors. Some model names could not be verified.
- **Grype's risk score:** the weighting is unpublished.
- **Trivy:** the lack of native EPSS and KEV is inferred from an unanswered feature request, not stated in its docs.
- **OSV-Scanner and OpenVEX:** a reported OpenVEX output flag is not in the official docs.
- **CycloneDX VEX:** its status and justification vocabulary was not verified against the specification.
- **BOD 26-04:** the remediation day values in its table were not captured. Whether Vulnrichment covers every CVE or only recent ones is disputed.
- **OpenSSF governance:** OpenSSF pages disagree on which working group hosts the SBOM Everywhere SIG. How OpenSSF governs the Google-owned OSV-Scanner is unclear.
- **Qualys:** its 85% claim may date from 2022.
- **Snyk:** its pages list reachability languages inconsistently.
- **Missing details:** VEX support for Snyk, Semgrep, Socket, GitHub, JFrog, Tenable and Qualys, and Wiz's scoring model, were not established.
