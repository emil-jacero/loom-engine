# The programs of the lesson test

They run the test that [the design](../../docs/milestones/8-recall-verification/lesson-test.md) describes: do the lessons of Loom help when the feedback is poor, and do they beat simpler ways?

```bash
python3 eval/lessons/run.py check                 # the companies, the notices and the size of a run
python3 eval/lessons/run.py stand-in              # a whole run on a stand-in whose result is known, about a minute
python3 eval/lessons/run.py stand-in --poor       # the same with lessons that teach nothing: every mark must fail
python3 eval/lessons/run.py dry --limit 5         # ten cases that never count, on the real model
python3 eval/lessons/run.py look 1 --limit 100    # the scored run
python3 -m unittest discover -s eval/lessons/tests
```

`dry` and `look` cost money and need the word of the owner. They read `ANTHROPIC_BASE_URL` and `ANTHROPIC_API_KEY`, and without the first they go to the API of Anthropic itself. The first line that they print names the address. `--limit` is the most dollars that a run may cost at the list price. `look` refuses to start until `marks.json` says `"status": "set"`, by whom and when. That change is committed before the first scored run. A scored run keeps a copy of the marks, and after that the program takes no other ones.

A run keeps every answer under `.loom/lessons/`, so a run that stopped goes on with the same command. The first Ctrl-C or `kill` lets the calls under way end and stops the run. A second process on the same folder is refused. When the API refuses the key, the run stops, and no notice counts as wrong for it. The programs need Python 3.14 or newer and nothing else.

| File | What it holds |
| --- | --- |
| `cases.py`, `companies/`, `notices.json` | The notices, the hidden rules, and the person that code plays |
| `ways.py` | The agent at the bid desk, and what each way puts beside the notice |
| `distiller.py`, `tools.json` | Loom's own distiller, with the snapshot folder and the tools that it gets |
| `model.py` | The model API: the retries, the bill and the stops |
| `look.py` | The order of a run, and what is on disk |
| `report.py`, `marks.json` | The numbers and the pass marks |
| `standin.py`, `expected.py` | The stand-in for the model, and its result, worked out by hand |
| `power.py` | How small a lead the test can see |
| `tests/loom/` | The requests and the snapshot folder of a real `loom` run of 2026-12-23, to compare with |

The programs load the code of the distiller from `workflows/recall/`, of its tools from `modules/snapshot/` and of the lesson reader from `modules/role/`. After a change there, run the tests: they compare every request with the recorded ones.

## The notices

`notices.json` holds 1,400 public calls for tenders from TED, Tenders Electronic Daily (https://ted.europa.eu), published from 2026-07-01 to 2026-11-30. It is the file of the policy test, unchanged. TED allows the reuse of its notices. How they were picked is in [the data note](../../docs/milestones/2-feedback/policy-look-1/data.md). The first 800 teach, the next ten are for the dry run, and the rest test.

Do not show the files in `companies/` to a model that takes part in the test.
