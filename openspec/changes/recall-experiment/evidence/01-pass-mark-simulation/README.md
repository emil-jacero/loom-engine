# The pass mark of the recall experiment, simulated

Throwaway check from the explore of `recall-experiment`, 2026-11-29. It calls no model.

## Hypothesis

A pass mark that counts only the differing questions, at the chance of the MVP's 9 wins of 10, is met often enough by a real gain when the test batch holds 100 questions and each question runs three times.

## Setup

One Python file with no dependency. It copies nothing from the repo. Every rate in it is assumed: the share of questions that the model gets right with no recall, a tenth that flip like a coin, 5 flips in 100 runs elsewhere, and a recall that breaks 3 of 100 right answers.

## Run

    python3 simulate.py

## Outcome

    differing questions: wins needed (chance)
      5:None  6:None  7:7(0.0078)  8:8(0.0039)  9:9(0.0020)  10:9(0.0107)  11:10(0.0059)  12:11(0.0032)  13:12(0.0017)  14:12(0.0065)  15:13(0.0037)  16:13(0.0106)  17:14(0.0064)  18:15(0.0038)  19:15(0.0096)  20:16(0.0059)  21:17(0.0036)  22:17(0.0085)  23:18(0.0053)  24:19(0.0033)  25:19(0.0073)  26:20(0.0047)  27:20(0.0096)  28:21(0.0063)  29:22(0.0041)  30:22(0.0081)
    
    share that meets the mark (mean differing questions); 10% coin flips, recall breaks 3% of the right ones
      right 50%, recall fixes 0% of the wrong: N=40 x1:   0% ( 5.8) | N=40 x3:   0% ( 3.1) | N=60 x1:   0% ( 8.8) | N=60 x3:   0% ( 4.6) | N=100 x1:   0% (14.7) | N=100 x3:   0% ( 7.7)
      right 50%, recall fixes 30% of the wrong: N=40 x1:   8% ( 9.7) | N=40 x3:  11% ( 7.7) | N=60 x1:  14% (14.6) | N=60 x3:  23% (11.6) | N=100 x1:  27% (24.4) | N=100 x3:  45% (19.3)
      right 50%, recall fixes 50% of the wrong: N=40 x1:  26% (12.3) | N=40 x3:  38% (10.8) | N=60 x1:  45% (18.5) | N=60 x3:  64% (16.3) | N=100 x1:  74% (30.9) | N=100 x3:  89% (27.1)
      right 50%, recall fixes 70% of the wrong: N=40 x1:  52% (14.9) | N=40 x3:  67% (13.9) | N=60 x1:  77% (22.4) | N=60 x3:  90% (20.9) | N=100 x1:  95% (37.4) | N=100 x3:  99% (34.9)
      right 65%, recall fixes 0% of the wrong: N=40 x1:   0% ( 6.0) | N=40 x3:   0% ( 3.3) | N=60 x1:   0% ( 9.1) | N=60 x3:   0% ( 4.9) | N=100 x1:   0% (15.2) | N=100 x3:   0% ( 8.2)
      right 65%, recall fixes 30% of the wrong: N=40 x1:   3% ( 8.5) | N=40 x3:   3% ( 6.2) | N=60 x1:   4% (12.8) | N=60 x3:   6% ( 9.4) | N=100 x1:   8% (21.3) | N=100 x3:  12% (15.6)
      right 65%, recall fixes 50% of the wrong: N=40 x1:   8% (10.1) | N=40 x3:  11% ( 8.2) | N=60 x1:  15% (15.2) | N=60 x3:  21% (12.3) | N=100 x1:  28% (25.3) | N=100 x3:  44% (20.5)
      right 65%, recall fixes 70% of the wrong: N=40 x1:  17% (11.7) | N=40 x3:  27% (10.2) | N=60 x1:  32% (17.6) | N=60 x3:  47% (15.2) | N=100 x1:  57% (29.3) | N=100 x3:  77% (25.4)

Hypothesis held in part. With the model right on half of the questions, a recall that fixes half of the wrong answers meets the mark in 89 of 100 cases (100 questions, three runs). With the model right on 65 of 100, it meets it in 44 of 100 cases. The rates are assumed, so the numbers show how the mark behaves, and not what the experiment will give.
