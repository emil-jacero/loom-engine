# Retrieval Systems and Knowledge Graphs for LLMs: Storage and Selection

Research date: 2026-11-18. Most sources below are 2024-2025 papers and blogs; I found no reliable 2026 primary sources in this pass, so the "current state" is as of the latest material I could verify. Items marked (secondary) come from blog or aggregator coverage that I did not check against the primary source.

## Graph-based RAG: when a knowledge graph pays for its indexing cost

### Takeaway
Graph RAG wins on global or multi-hop questions over a corpus, but full GraphRAG pays an LLM call per chunk plus an LLM summary per community at index time. Cheaper graph variants (LightRAG, LazyGraphRAG, HippoRAG) move cost around, and none of the numbers below are independent replications.

### Cited Findings
- Microsoft GraphRAG builds an entity/relation graph with an LLM over every chunk, then LLM-summarizes communities; indexing cost is dominated by these LLM calls. Community reports say extraction is roughly 75% of indexing cost, but that figure comes from a single Medium post (secondary) — [Medium/Graph Praxis](https://medium.com/graph-praxis/the-graphrag-cost-cliff-how-33-000-became-33-in-eighteen-months-be1b0fbe37e4)
- A secondary analysis cites a Microsoft Research AP News benchmark at about $1,544 per million tokens for GraphRAG indexing versus about $1.45 per million tokens for vector RAG; I could not confirm this figure against Microsoft's own publication — [DEV Community](https://dev.to/saurabh_naik_b213f3bbeafe/graphrag-vs-vector-rag-when-the-knowledge-graph-pays-for-itself-3386)
- LazyGraphRAG (Microsoft Research, published 2024-11-25; editor's note June 2025 says integrated into Microsoft Discovery and Azure Local): indexing cost "identical to vector RAG and 0.1% of the costs of full GraphRAG"; defers LLM work to query time. At 4% of GraphRAG global-search query cost it outperforms the listed baselines on local and global queries. Evaluated on 5,590 AP news articles with 100 synthetic queries (50 local, 50 global), LLM-judged pairwise on comprehensiveness, diversity and empowerment; the authors report no exact win-rate numbers in text. — [Microsoft Research blog](https://www.microsoft.com/en-us/research/blog/lazygraphrag-setting-a-new-standard-for-quality-and-cost/)
- LightRAG (Guo et al., arXiv 2410.05779, Findings of EMNLP 2025): graph-structured index with dual-level retrieval (low-level entity/relation lookup, high-level theme retrieval), paired with vector search, plus an incremental update algorithm that avoids full re-indexing. Accuracy and efficiency gains are the authors' own claims. Code: HKUDS/LightRAG. — [arXiv HTML](https://arxiv.org/html/2410.05779v3), [ACL Anthology](https://preview.aclanthology.org/new-sigs/2025.findings-emnlp.568/)
- HippoRAG (Gutierrez et al., NeurIPS 2024, OSU and Stanford): LLM builds a schemaless KG as an "artificial hippocampal index"; Personalized PageRank over the graph does multi-hop retrieval in one step. Authors report up to 20% gains on multi-hop QA over prior SOTA, and single-step retrieval matching or beating IRCoT at 10-20x lower cost and 6-13x faster. These are author-reported. — [NeurIPS proceedings](https://papers.nips.cc/paper_files/paper/2024/hash/6ddc001d07ca4f319af96a3024f6dbd1-Abstract-Conference.html), [arXiv HTML](https://arxiv.org/html/2405.14831v3)
- RAPTOR (Sarthi et al., ICLR 2024, Stanford): chunks are embedded, clustered, each cluster summarized, and the process repeats, giving a tree of summaries at several abstraction levels; retrieval draws from all levels. Authors report a 20% absolute accuracy gain on QuALITY with GPT-4. I read only abstracts and listings, not the full paper. — [ICLR proceedings](https://proceedings.iclr.cc/paper_files/paper/2024/hash/8a2acd174940dbca361a6398a4f9df91-Abstract-Conference.html), [official repo listing](https://www.paperswithcode.com/paper/raptor-recursive-abstractive-processing-for)

### Inferences
- The cost of graph building scales with corpus tokens times an extraction call, not with query volume. A corpus that changes often pays that cost repeatedly under full GraphRAG; LightRAG's incremental updates and LazyGraphRAG's deferred LLM use exist to avoid this.
- Graphs help where the answer needs relations across passages (multi-hop, "what are the main themes"). For single-passage fact lookup, the evidence I found does not show graph methods beating hybrid vector + BM25 retrieval, and they add index-time cost for no clear gain.
- RAPTOR-style summary trees serve the same "global question" niche as community summaries, at lower build cost than full GraphRAG (it needs no entity extraction), but I found no independent cost comparison.

### Gaps
- No independent head-to-head benchmark of GraphRAG, LightRAG, HippoRAG and RAPTOR on the same corpus and cost budget. Numbers are from each method's own paper.
- Could not confirm the $1,544 vs $1.45 per-million-token figure from Microsoft's own publication.
- Did not check HippoRAG 2 or other 2025-2026 graph-RAG follow-ups.

## Hybrid retrieval (BM25 + vector + reranking) and contextual chunking

### Takeaway
The best-supported default is hybrid lexical plus dense retrieval with a reranker, plus chunk-level context prepended before embedding. Anthropic's own measurements show each layer cutting retrieval failures; lexical BM25 is a strong baseline that dense retrievers often fail to beat zero-shot.

### Cited Findings
- Anthropic Contextual Retrieval (primary post, fetched): top-20 retrieval failure rate with Gemini Text 004 embeddings: baseline 5.7%; contextual embeddings 3.7% (-35%); contextual embeddings + contextual BM25 2.9% (-49%); plus reranking 1.9% (-67%). Context per chunk is 50-100 tokens generated by an LLM. Build cost cited at $1.02 per million document tokens, reduced with prompt caching (up to 90% cost reduction, per Anthropic). Initial retrieval top-150, reranked to top-20; top-20 was the best of 5, 10, 20 tested. Documents under 200k tokens may be placed directly in the prompt without RAG. — [Anthropic engineering](https://www.anthropic.com/engineering/contextual-retrieval)
- Anthropic gives no failure-rate figure for BM25 alone; its conclusion is only that Embeddings+BM25 beats embeddings alone. — [Anthropic engineering](https://www.anthropic.com/engineering/contextual-retrieval)
- BEIR (Thakur et al., arXiv 2104.08663, NeurIPS 2021 Datasets track): BM25 is a robust zero-shot baseline. Dense retrievers are cheaper but often generalize worse than BM25 under domain shift; reranking and late-interaction models score best zero-shot at high compute cost. A cross-encoder reranker on BM25 candidates was the best overall. BM25 is clearly worse in-domain on MS MARCO (one summary: 7-18 points behind neural methods). — [arXiv](https://arxiv.org/pdf/2104.08663) (per-dataset numbers from secondary summaries, not checked against the paper's tables)
- Late chunking (Günther et al., arXiv 2409.04701, Jina AI): embed the whole document with a long-context embedding model first, then pool token embeddings into chunks, so each chunk embedding carries document context without an LLM call. Needs no training. On SciFact, nDCG@10 was 64.20% for traditional chunking, 66.10% for late chunking, 63.89% for no chunking (Jina repo; small single-benchmark gain). Requires a long-context embedding model (jina-embeddings-v2 handles 8,192 tokens). — [arXiv](https://arxiv.org/html/2409.04701v1), [Jina blog](https://jina.ai/news/late-chunking-in-long-context-embedding-models/), [code](https://github.com/jina-ai/late-chunking)

### Inferences
- Contextual retrieval and late chunking attack the same problem (chunks losing document context) at different costs: contextual retrieval pays an LLM call per chunk once at index time; late chunking pays nothing extra for an LLM but needs a long-context embedder and showed only a small gain on one benchmark.
- Reranking is the highest-leverage cheap addition in Anthropic's numbers (-67% total with it), but it adds per-query latency and cost.

### Gaps
- No primary-source numbers for BM25-only in Anthropic's experiment; the 49% figure is combined with contextual embeddings.
- Late chunking evidence is a single small benchmark from the authors' own repo; no independent replication found.
- A skills-site variant reported different contextual retrieval numbers (3.5%, 1.9%, 1.3%); I treated it as unreliable because it contradicts the primary post.

## Code context: repo maps, precise indexes, and grep/agentic search

### Takeaway
Two approaches are in use. Code-specific structure (tree-sitter tags, PageRank-ranked repo maps, SCIP precise indexes) gives an orientation map or precise navigation; agentic grep gives fresh, exact lookup. The evidence favors agentic search as the primary mechanism for an agent working in a live repo, with structure-based indexes as a supplement. The evidence for that claim is mostly secondary.

### Cited Findings
- Aider's repo map moved from ctags to tree-sitter (blog, 2023-10-22). It extracts definitions and references, then ranks identifiers. Later analyses describe a directed reference graph ranked with PageRank (networkx); I could not confirm current details from aider's source, so these are secondhand. — [Aider repomap post](https://aider.chat/2023/10/22/repomap.html), [Aider supported languages](https://aider.chat/docs/languages.html)
- Sourcegraph Precise Code Navigation uses SCIP (language-agnostic index format, which replaced LSIF for new indexers) to resolve definitions and references across repos. It is opt-in, requires an uploaded index per repository, and falls back to search-based navigation when no index exists. Incremental indexing reindexes only changed files. Available on Enterprise plans per the docs. — [Sourcegraph docs](https://sourcegraph.com/docs/code-navigation/precise-code-navigation), [SCIP announcement](https://sourcegraph.com/blog/announcing-scip)
- Claude Code's retrieval: multiple secondary sources say early Claude Code used a RAG setup with a local vector database and that Anthropic later moved to agentic grep-style search. One source attributes to Boris Cherny the statement that "agentic search generally works better"; one gives May 2025 as the date. I could not verify either against a primary Anthropic source. — [MindStudio](https://www.mindstudio.ai/blog/is-rag-dead-what-ai-coding-agents-use-instead), [yage.ai](https://yage.ai/share/why-coding-agents-still-use-grep-en-20260327.html)
- Freshness argument (secondary): a file edit is visible to grep-based search immediately, while a vector index lags until re-embedding. Chunking can sever code structure, which grep does not do.
- Counterpoint (vendor source, Milvus, secondary): grep-only search wastes tokens, and vector search reduced token use by 40% versus raw grep. Treat as vendor-sourced. Another source notes that over heterogeneous prose, vector indexes still win over grep. — [Morph / jacar.es summaries](https://jacar.es/en/code-agents-without-vector-search/)

### Inferences
- For code, identifiers and file paths are a natural lexical index. Grep plus iterative query refinement uses that structure directly, which may explain why it beats chunk-embedding for code in agentic loops.
- Precise indexes (SCIP) are most valuable for cross-repo "find all references" that grep cannot resolve accurately; they cost CI indexing and infrastructure.
- Repo maps are a cheap orientation layer for an agent that cannot read the whole repo; their value depends on ranking quality, which I could not evaluate.

### Gaps
- No controlled benchmark comparing agentic grep against pre-built code graphs or vector indexes on the same tasks that I could find or verify in this pass.
- Did not locate or check "graphify"-style codebase-graph tools or their evaluations.
- Claude Code's internal retrieval design is documented only through secondary sources.

## Long-context degradation: why stuffing context is not a substitute for retrieval

### Takeaway
Claimed context windows overstate usable context. Performance drops with input length even on trivial tasks, and the drop is faster when the target is semantically distant from the query. Literal-match needle tests overstate models' ability.

### Cited Findings
- Chroma "Context Rot" (Hong, Troynikov, Huber; technical report, July 2025): held task difficulty constant while varying input length; across 18 LLMs, reliability declined as input grew. Even trivial tasks (repeated words) degraded, with models returning unrelated words or no answer. Degradation worsened as semantic similarity between target and query fell. Position of the relevant information also mattered. Mechanism not established. The study reports 194,480 total LLM calls per one summary. — [Chroma research](https://research.trychroma.com/context-rot), [GitHub](https://github.com/chroma-core/context-rot). Secondary summaries cite these figures; I did not read the full report.
- NoLiMa (Modarressi et al., ICML 2025, Adobe): needles share little literal wording with the question, so the model must make latent associative links. Of 12 models claiming at least 128K context, 10 fell below 50% of their short-length baselines at 32K. GPT-4o fell from 99.3% to 69.7%. Authors attribute the decline to attention. Dataset and code are public (github.com/adobe-research/NoLiMa). — [arXiv v2](https://arxiv.org/html/2502.05167v2), [ICML](https://icml.cc/virtual/2025/poster/46685)
- RULER (Hsieh et al., arXiv 2404.06654, NVIDIA, 2024): models that nearly pass vanilla needle-in-a-haystack still degrade with length. Abstract says only four of the tested models (GPT-4, Command-R, Yi-34B, Mixtral) keep satisfactory performance at 32K, although all claim 32K or more; the README gives a different count (about half the models), so versions disagree. — [arXiv/aminer summary](https://www.aminer.org/pub/661743e913fb2c6cf6439dd5/ruler-what-s-the-real-context-size-of-your-long-context-language), [GitHub](https://github.com/hsiehjackson/RULER)

### Inferences
- Long context is not a free replacement for retrieval, but these benchmarks test models of 2024-2025. Newer models score better on NoLiMa (v3 note mentions GPT-4.1), yet the same v3 note says decline still starts at contexts well below the claimed maximum. I did not find 2026 results.
- The similarity effect in Chroma's study suggests a retrieval layer should return fewer, more directly relevant items rather than large dumps.

### Gaps
- No 2026 evaluations of current frontier models on these benchmarks were found in this pass.

## Structured lookups (SQL, key-value) vs semantic search for decisions and facts

### Takeaway
I did not research this key question in this pass, so there are no sourced findings. The Anthropic result that documents under 200k tokens can sit directly in the prompt is the only related evidence here, and it is about context length, not structured storage.

### Cited Findings
- None verified in this pass.

### Inferences
- Exact-match fields (IDs, dates, status, owner) are a case where lexical or structured filtering should beat embedding similarity, based on BEIR's finding that BM25 is strong on out-of-domain exact-term retrieval. This is an inference, not a tested result for structured stores.

### Gaps
- No sourced evidence on SQL or key-value lookup versus semantic search for decisions and facts. This needs a separate search (e.g. text-to-SQL and structured-memory evaluations, Mem0/Zep-style memory benchmarks such as LoCoMo or LongMemEval).

## Overall gaps for the platform decision
- Almost all quantitative claims come from method authors or secondary blogs. Independent comparisons across storage forms on one corpus and one cost budget were not found.
- The "current as of 2026-11" constraint is only partly met. The newest verifiable material is 2025, plus 2026 blog posts I did not open.
- Not covered: HippoRAG 2, graphify-style tools, memory-system benchmarks, and any structured-store evaluation.
