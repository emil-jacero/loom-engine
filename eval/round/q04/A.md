# Deployment-specific CVE severity: how reachability, EPSS, VEX and AI are used, and how well they work

**Summary.** Tools score severity for one deployment by layering context on top of CVSS: exploit likelihood (EPSS, KEV, SSVC), reachability (static call graphs or runtime telemetry), and VEX statements that mark a product `not_affected` or `affected`. OpenSSF does not publish a scoring engine. It supplies the plumbing: the OpenVEX format, the OSV schema, a January 2026 industry review of VEX, and AI work in its AI/ML Security Working Group (OSS-CRS, model signing). Commercial tools (Snyk, Endor Labs, JFrog, Semgrep, Oligo, Sysdig) say they cut alert noise by 78–99%, but those figures come from the vendors themselves. Independent evidence is weaker. A 2026 benchmark found OSV-Scanner and Trivy at about 26–27% precision, with reachability barely helping. LLM agents reached about 80% F1 on affected/not-affected calls but did worse at saying why. EPSS is useful, but critics say it lags exploitation more than it predicts it.

## The inputs to deployment-specific severity

Most products combine five kinds of signal:

- **CVSS v4.0 Threat and Environmental metrics.** v4.0 replaced the Temporal group with a single Exploit Maturity metric (Attacked / PoC / Unreported). It lets analysts override base values with Modified Base metrics and security requirements, and names each combination (CVSS-B, -BT, -BE, -BTE) ([Rapid7](https://www.rapid7.com/blog/post/2023/08/14/whats-new-in-cvss-v4/); [Sysdig](https://sysdig.com/blog/cvss-version-4-0-whats-new)). One field guide warns that an unset Exploit Maturity value scores as worst-case, which inflates severity ([InfoSec Write-ups](https://infosecwriteups.com/cvss-v4-0-the-practical-field-guide-for-vulnerability-management-5b5a59728456)).
- **EPSS.** FIRST's probability of exploitation within 30 days. v4 shipped in March 2025 ([Infosecurity Europe](https://infosecurityeurope.com/en-gb/blog/future-thinking/how-to-integrate-epssv4-vulnerability-system.html)).
- **SSVC via CISA Vulnrichment.** Since February 2024, CISA's ADP has added three SSVC decision points to new CVE records: exploitation, automatable and technical impact ([CISA](https://cisa.gov/news-events/news/unlocking-vulnrichment-enriching-cve-data); [GitHub](https://github.com/cisagov/vulnrichment)). The mission and well-being decision points are left for each organisation to fill in.
- **Reachability.** Whether the vulnerable code is called, either statically (call graphs) or at runtime (loaded or executed code).
- **VEX.** A supplier's or operator's statement about whether a product is actually affected.

Base data is getting thinner. Since 15 April 2026, NIST enriches only KEV, federal and EO 14028 "critical" software CVEs as a priority. It moved about 29,000 older unenriched CVEs to "Not Scheduled" and no longer produces its own CVSS score when a CNA has supplied one ([NIST](https://www.nist.gov/news-events/news/2026/04/nist-updates-nvd-operations-address-record-cve-growth); [Help Net Security](https://helpnetsecurity.com/2026/04/16/nist-national-vulnerability-database-nvd-enrichment); [CSA](https://labs.cloudsecurityalliance.org/research/csa-research-note-nist-nvd-enrichment-overhaul-20260429-csa/)). That shifts more weight onto EPSS, SSVC and vendor feeds.

## OpenSSF's role

OpenSSF's contribution is standards and research, not a scoring product.

**OpenVEX.** Each OpenVEX statement links a product, a vulnerability and a status: `not_affected`, `affected`, `fixed` or `under_investigation`. A `not_affected` statement must include a justification or impact statement. Documents are JSON-LD, identify products by purl, and are designed to work with Sigstore and in-toto ([OpenVEX spec](https://github.com/openvex/spec/blob/07cfbe5c4c371c3567d8a798f06d4b1408901304/OPENVEX-SPEC.md)). The spec still calls itself a draft at v0.2.0 ([OpenSSF, 2023](https://openssf.org/blog/2023/09/07/vdr-vex-openvex-and-csaf/?hsLang=en)). OpenSSF has promoted pairing OpenVEX with open-source scanners ([OpenSSF](https://openssf.org/?p=4293)).

**State of VEX report (January 2026).** OpenSSF's "Signal in the Noise" report calls VEX "more like a promise than a practice" ([OpenSSF](https://openssf.org/?p=9405)). Its main points:

- Red Hat, openSUSE and Microsoft publish CSAF VEX. Cisco requires VEX from suppliers by contract. Chainguard runs an OpenVEX feed, and the Go toolchain and Kubescape consume OpenVEX.
- The gaps are no common discovery protocol, no shared signing across formats (consumers trust a file because of where it is hosted), immature CSAF tooling whose validators miss logical errors, inconsistent purl/CPE mapping, and weak incentives for maintainers to publish.
- It recommends federated discovery (possibly hosted by OpenSSF), maintained VEX libraries for Go, Python and Java, GUAC-based identifier matching, and CSAF 2.1 with EPSS built in.
- It contains **no quantitative accuracy data** and **does not mention AI**.

**OSV schema and OSV-Scanner.** The OSV schema lives in OpenSSF's Vulnerability Disclosures WG ([OpenSSF](https://openssfv2.lfprojects.linuxfoundation.org/?p=2879)). Its `severity` field holds CVSS vectors, with v4 now covered ([OSV schema](https://cvedb.github.io/osv-schema); [OSV data quality](https://google.github.io/osv.dev/data_quality.html)). The schema has no standard slot for ecosystem-specific severities, so publishers put them in `database_specific` ([osv-discuss](https://groups.google.com/g/osv-discuss/c/35gkxpW1Scs)). Google's OSV-Scanner runs govulncheck's call analysis by default for Go. Rust analysis is experimental: it reads DWARF debug info and runs dependencies' `build.rs` scripts, so it can execute untrusted code ([OSV-Scanner docs](https://google.github.io/osv-scanner/usage/scan-source)).

**AI/ML Security Working Group.** The group has published Model Signing v1.0 and a secure-AI-lifecycle whitepaper ([OpenSSF one-pager Q4 2025](https://openssf.org/wp-content/uploads/2026/01/OpenSSF-AI-One-Pager-Q4-2025.pdf); [Linux Foundation](https://www.linuxfoundation.org/press/openssf-celebrates-global-momentum-ai/ml-security-initiatives-and-golden-egg-award-winners-at-community-day-europe)). In April 2026 it adopted OSS-CRS, an orchestration framework from DARPA's AIxCC competition for LLM-based bug-finding and fixing.

- Team Atlanta found 25 vulnerabilities in 16 projects with it.
- A manual review of 630 AI-generated patches found **20–40% semantically wrong even though they passed all automated checks**.
- OpenSSF therefore plans "human connectors" to triage AI reports before they reach maintainers ([OpenSSF](https://openssf.org/?p=10753)).

OSS-CRS is about finding and patching vulnerabilities, not scoring them. OpenSSF has not published an AI-based severity or VEX generator.

## Open-source tools

| Tool | Context signals | How it decides | Notes |
|---|---|---|---|
| govulncheck | Symbol-level call graph (Go) | Reports only reachable vulnerable symbols; `package`/`module` modes trade precision for speed | Needs a successful build ([Go docs](https://go.googlesource.com/website/+/08809b7f2bf270a24665e8e2976acc8a0c3c5a86/_content/security/vulncheck.md)) |
| OSV-Scanner | govulncheck for Go; experimental Rust and JAR | Flags unreachable findings rather than hiding them | Google project using the OpenSSF OSV schema ([docs](https://google.github.io/osv-scanner/usage/scan-source)) |
| Trivy | VEX (OpenVEX, CycloneDX, CSAF), Aqua's VEX Hub | Suppresses `not_affected`; trusts maintainer-published VEX by default | Supports subcomponent-scoped statements ([Trivy docs](https://trivy.dev/docs/v0.56/supply-chain/vex/repo/)) |
| Grype | OpenVEX file via `--vex` | Ignores `fixed`/`not_affected` by default | File-based ([Anchore PR](https://github.com/anchore/grype/pull/1397)) |
| Kubescape, Chainguard feed | OpenVEX | Publishes or consumes VEX | Named in the OpenSSF report ([OpenSSF](https://openssf.org/?p=9405)) |

## Commercial products

| Product | Signals | AI use | Reported effect (vendor's own figure unless noted) |
|---|---|---|---|
| Snyk Risk Score | Reachability, exploit maturity, EPSS, CVSS, transitive depth, social trends, business impact → 0–1000 | DeepCode engine maps the app's call graph onto dependency call graphs | Reachability coverage for high/critical JS and Python up from 60% to 90%; some ecosystems still Early Access ([Snyk docs](https://docs.snyk.io/manage-risk/prioritize-issues-for-fixing/reachability); [Snyk](https://snyk.io/blog/introducing-new-risk-score)) |
| Endor Labs | Function-level reachability plus EPSS, fix availability, production context | Supplies call-path evidence to AI coding and remediation agents | 92% fewer SCA findings ([Endor Labs](https://www.endorlabs.com/use-case/sca-with-reachability)) |
| JFrog Contextual Analysis | Per-CVE "applicability" scanners; about a third ignore reachability and check configuration instead | Scanners are written by JFrog's research team | 78% of CVE cases not applicable in the top 200 Docker Hub images (2022, vendor study) ([JFrog docs](https://docs.jfrog.com/security/docs/contextual-analysis-of-cves); [InfoWorld](https://www.infoworld.com/article/3677550/most-reported-cves-for-docker-hub-images-are-harmless.html)) |
| Semgrep Supply Chain | Dataflow reachability in 10–12 languages | Semgrep Assistant runs LLM triage | Up to 98% fewer false positives; users agree with Assistant over 96% of the time (SAST triage) ([Semgrep](https://semgrep.dev/products/semgrep-supply-chain); [Semgrep AI blog](https://ai.semgrep.dev/blog/2025/semgrep-is-confidently-handling-60-of-all-triage-for-users-without-reducing-coverage)) |
| Oligo, Sysdig, Qualys | Runtime: loaded or executed libraries and functions | — | Oligo says about 85% of CVEs never execute; Sysdig says scope shrinks by over 95% ([Oligo](https://www.oligo.security/runtime-savings-calculator); [Sysdig](https://sysdig.com/blog/smarter-vulnerability-management-with-in-use-prioritization); [Qualys](https://blog.qualys.com/product-tech/2026/10/12/runtime-vulnerability-reachability-containers)) |

Gartner's 2026 Hype Cycle lists "Reachability Analysis" and "Agentic Application Security Testing" as separate categories ([Endor Labs](https://www.endorlabs.com/learn/endor-labs-recognized-by-gartner-r-in-the-2026-hype-cycle-tm-for-application-security)). Semgrep itself argues that transitive call-graph reachability often labels issues "reachable" when the parameter or configuration conditions needed for exploitation are not met ([Semgrep](https://semgrep.dev/blog/2024/overrated-and-underperforming-transitive-reachability-analysis)).

## How accurate are they?

### EPSS

The EPSS team's own v4 figures: at about 74.6% coverage, prioritising CVSS 7+ means working on about 50.7% of CVEs with about 6% efficiency. EPSS reaches similar coverage with about 6% of the effort and about 47% efficiency ([Empirical Security](https://research.empiricalsecurity.com/research/introducing-epss-version-4)). These numbers have not been independently replicated.

The original paper admits that its exploitation labels come from IDS signatures, so attacks that sensors miss are not counted ([Jacobs et al.](https://arxiv.org/pdf/1908.04856)). CMU SEI says EPSS's applicability is "much narrower than people might expect", criticises its opacity, and says it should not be used on its own ([SEI](https://sei.cmu.edu/blog/probably-dont-rely-on-epss-yet/)). A 2024 study of high-severity KEV CVEs concludes that EPSS behaves more like a trailing indicator than a predictor ([Parla](https://arxiv.org/abs/2411.02618)).

### Static reachability

**VEX-Bench (September 2026, Purdue and Red Hat)** is the most direct ground-truth test. It has 75 hand-labelled cases covering 67 CVEs across Go, Java and Python in real projects with a median of about 273K lines of code. Only 29.3% of cases were actually affected ([VEX-Bench](https://arxiv.org/html/2609.08040v1)).

| Tool | Scope | Precision | Recall | F1 |
|---|---|---|---|---|
| OSV-Scanner | All 75 | 27.4% | 77.3% | 40.5% |
| Trivy | All 75 | 26.0% | 59.1% | 36.1% |
| OSV-Scanner, reachability mode | Go (30) | 28.6% | 85.7% | 42.9% |
| govulncheck | Go (30) | 22.2% | 28.6% | 25.0% |

Other VEX-Bench findings:

- govulncheck finished only 19 of 30 Go cases because it needs a successful build.
- About 70% of the reachability tools' false positives were cases the annotators had labelled `code_not_reachable`. The tools see that a vulnerable function is in the call graph but cannot tell whether the path is feasible.

Other studies point the same way:

- An NDSS 2026 npm study estimates that 68.28% of package-level alerts are noise ([NDSS](https://www.ndss-symposium.org/wp-content/uploads/2026-f1902-paper.pdf)).
- Veracode researchers found that static call graphs produce both false positives and false negatives, and are incomplete in dynamic frameworks such as Spring and Rails ([arXiv](https://arxiv.org/pdf/1909.00973)).
- A thesis shows static SCA missing vulnerabilities in Spring Boot because of reflection ([DiVA](https://www.diva-portal.org/smash/get/diva2:2069186/FULLTEXT01.pdf)).

So static reachability errs in both directions. Vendor noise-reduction percentages say how much gets filtered, not how much of the filtering was correct.

### LLM-based judgments

- **VEX-Bench.** Claude Opus 4.6 had the best status F1 (81.6%). GPT-5.5 had the best precision (88.7%) and status accuracy (89.3%). All nine models were less accurate at the *justification* than at the status, and GPT-5.5 was the only one above 70% justification macro-F1. Because OpenVEX requires a justification for `not_affected`, this weakness matters directly ([VEX-Bench](https://arxiv.org/html/2609.08040v1)).
- **SSVC prediction.** Four smaller models predicting SSVC decision points against Vulnrichment labels reached F1 up to 0.79 for Exploitation but only 0.43 for Mission & Wellbeing. Agreement on final outcomes was slight (unweighted κ 0.06–0.10), and every model over-prioritised ([Al Haddad et al., 2025](https://arxiv.org/html/2510.18508)).
- **Patches.** OSS-CRS's 20–40% rate of semantically wrong patches shows that automated validation does not catch everything ([OpenSSF](https://openssf.org/?p=10753)).

## How AI is used

Four patterns show up:

1. **Call-graph and dataflow building.** Snyk's DeepCode is applied to reachability ([Snyk](https://snyk.io/blog/Reachability-for-vuln-prioritization/)). The Savant research system adds LLM reasoning to reachability and admits the result depends on how well the model understands the code ([Savant](https://arxiv.org/html/2506.17798v1)).
2. **Finding triage.** Semgrep Assistant auto-triages about 60% of new SAST findings ([Semgrep](https://ai.semgrep.dev/blog/2025/semgrep-is-confidently-handling-60-of-all-triage-for-users-without-reducing-coverage)). ZeroFalse uses LLMs to filter static-analysis output ([ZeroFalse](https://arxiv.org/html/2510.02534)).
3. **Evidence for agents.** Endor Labs positions deterministic reachability as compact evidence for AI coding agents, so the agents do not try to work out reachability themselves ([Endor Labs](https://www.endorlabs.com/learn/endor-labs-named-a-representative-vendor-in-the-2026-gartner-r-innovation-insight-for-agentic-application-security-testing)).
4. **Autonomous find-and-fix.** OpenSSF's OSS-CRS, with humans kept in the loop.

EPSS is itself a machine-learning model, but nothing found here describes it as LLM-based. The OpenSSF VEX report does not discuss AI-generated VEX.

## What is uncertain

- **Vendor figures.** No independent study checks the noise-reduction claims (78%, 85%, 92%, 95%, 98%) or the 96% Semgrep agreement rate. Each vendor defines "reachable", "in use" or "agree" differently, and none publishes false-negative rates.
- **EPSS v4.** The performance numbers come from the EPSS team. No peer-reviewed independent replication of v4, or of the trailing-indicator critique, turned up.
- **Benchmark size.** VEX-Bench has only 75 cases, no JavaScript/npm, and no runtime or deployment context. Its results may not hold for containers, configuration-dependent CVEs or other languages.
- **Runtime vs static.** No source compares runtime reachability against static reachability on the same ground truth.
- **OpenSSF next steps.** Whether OpenSSF will build the federated VEX discovery service, the VEX libraries or an OpenVEX 1.0 is not settled. Nothing indicates it plans AI-assisted VEX or severity tooling.
- **AI-written VEX.** No source measures how often AI-generated `not_affected` statements are wrong in production, or who is liable when they are.
- **Coverage of SSVC and EPSS for the NVD backlog.** CISA's Vulnrichment covers far fewer CVEs than commercial feeds; one competitor reports 64,142 vs 244,866 ([VulnCheck](https://www.vulncheck.com/blog/automating-ssvc)). With NVD enrichment cut back, how complete the inputs are for older CVEs is not established.
