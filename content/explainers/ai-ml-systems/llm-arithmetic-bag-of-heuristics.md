---
# Skeleton from Lead ajuzmnhh (arxiv.org), picked 2026-12-26.
# published and reviewed are the pick time in India (make daily may move them to a Gap Day);
# make release keeps it (ADR-0012). verified: is the Author's alone (ADR-0007).
title: "Bag of heuristics: how LLMs do arithmetic without an algorithm"
description: "Llama3-8B answers arithmetic by summing small pushes from about 200 neurons per layer, measured on single-token numbers with operands up to 300."
kind: concept
vertical: ai-ml-systems
tags: ["interpretability", "llm-arithmetic", "llama", "mlp-neurons", "attention-heads"]
published: "2026-12-15T23:52:15+05:30"
verified: 2026-12-27
reviewed: "2026-12-27T00:14:44+05:30"
author: priya-castellan
# Optional: an image HastCode may use, beside this file, replaces the
# generated title card. Never a Source's image.
# hero: concept-name.png
# hero_alt: "What the image shows"
# Optional: related Explainer slugs and extra sources (title + url).
# related: [http-connection-reuse]
---

Give Llama3-8B the four tokens `226-68=` and it completes them with [158](https://arxiv.org/html/2410.21272v2#S4), writing out no steps. [Yaniv Nikankin and colleagues](https://arxiv.org/html/2410.21272v2#S2.SS1) traced how, in a paper [accepted to ICLR 2025](https://github.com/technion-cs-nlp/llm-arithmetic-heuristics). By their account the model neither runs a subtraction algorithm nor recalls a stored sum. A few attention heads, the units that move information between token positions, copy the two operands and the operator to the last position. There, ["200 neurons (roughly 1.5%) per layer"](https://arxiv.org/html/2410.21272v2#S3.SS1) each fire on a coarse number pattern and add a little to the logit, the score, of every answer that fits. The authors call it a "bag of heuristics".

Their abstract says models do arithmetic ["using neither robust algorithms nor memorization"](https://arxiv.org/html/2410.21272v2#abstract1). On which model, which numbers and how many prompts? We follow `226-68=` through the circuit, the set of heads and layers that carries the computation. Then we hold each number against the conditions the authors measured it under.

## TL;DR

- A **bag of heuristics** is the paper's name for how Llama3-8B answers arithmetic prompts: ["a combination of independent heuristics"](https://arxiv.org/html/2410.21272v2#S4), each one MLP neuron that fires on a number pattern and raises the logits of the answers that fit.
- The path: attention heads L16H21, L2H2 and L15H13 [copy the first operand, the operator and the second operand](https://arxiv.org/html/2410.21272v2#A2.SS2) to the last position, where the MLPs [from layer 16 on](https://arxiv.org/html/2410.21272v2#S2.SS2) write the answer.
- The evidence: the circuit [accounts for 96%](https://arxiv.org/html/2410.21272v2#S2.SS1) of the model's performance, and zeroing one heuristic's neurons costs [29% out of 95% accuracy](https://arxiv.org/html/2410.21272v2#S4.SS2) on average. The authors measured it on single-token numbers with operands from 0 to 300.
- The fix, as far as the paper goes: better arithmetic ["may require fundamental changes to training and architectures"](https://arxiv.org/html/2410.21272v2#S7), not activation steering. The cost is unknown, because the paper tests no fix.

## A bag of heuristics is many small rules, one neuron each

A **bag of heuristics** is a set of independent rules, each held by one neuron, whose small contributions add up to an answer. The paper's phrase is ["a combination of independent heuristics"](https://arxiv.org/html/2410.21272v2#S4). No single rule computes `226-68`. Each one raises the scores of the answers its pattern allows, and the right answer collects the most.

Four terms first. A **token** is one unit of the model's input or output, and here each number is one token. A **logit** is the score the model gives a candidate next token before scores become probabilities. An **MLP** (multi-layer perceptron) is the feed-forward block in each transformer layer. A **neuron** is one of its hidden units.

The paper [reads each MLP neuron as a key and a value](https://arxiv.org/html/2410.21272v2#S3.SS2). The key is a pattern over the input: the neuron's activation is high when the operands match it. The value is a vector that the neuron writes into the model's state in proportion to that activation. Projected onto the vocabulary, the value shows which tokens' logits it raises.

Two kinds follow. A [direct heuristic](https://arxiv.org/html/2410.21272v2#S3.SS2) fires on a pattern over both operands, and its value encodes the expected result. An indirect heuristic fires on one operand, and its value encodes features for later layers.

What does not count: a heuristic is not one stored prompt with its answer. One neuron serves many prompts.

## Three heads copy the prompt to the last position

Before any answer appears, three attention heads move the prompt's contents to the last position. In Llama3-8B, head L2H2 attends to the operator, L15H13 to the second operand and L16H21 to the first operand. Each [copies what it reads to the last position](https://arxiv.org/html/2410.21272v2#A2.SS2), so later layers find both operands and the operator in one place. LiHj names head j of layer i.

```mermaid
%% title: 226-68= in Llama3-8B: three heads copy the prompt to the last position, where MLP neurons add to the answer logits
flowchart LR
  A["Position 1: 226"] -->|"token 226"| M["MLP0, the first MLP"]
  B["Position 2: -"] -->|"token -"| M
  C["Position 3: 68"] -->|"token 68"| M
  M -->|"features of 226"| H1["Head L16H21"]
  M -->|"features of -"| H2["Head L2H2"]
  M -->|"features of 68"| H3["Head L15H13"]
  H1 -->|"first operand"| E["Position 4: ="]
  H2 -->|"operator"| E
  H3 -->|"second operand"| E
  E -->|"operands and operator"| N["MLPs from layer 16 on: about 200 neurons per layer"]
  N -->|"one heuristic raises 150 to 180"| S["Summed logits"]
  S -->|"highest logit"| R["Token 158"]
```

Walk it from the left; the paper draws its own version as [Figure 2b](https://arxiv.org/html/2410.21272v2#S2.F2.sf2). The prompt is [four tokens](https://arxiv.org/html/2410.21272v2#S2.SS1): `226`, `-`, `68` and `=`. Llama3-8B gives every number [up to 1,000 a single token](https://arxiv.org/html/2410.21272v2#A7).

First, MLP0, the MLP of the first layer, [changes the representation at the operand and operator positions](https://arxiv.org/html/2410.21272v2#S2.SS1). The paper treats it as part of the embedding and shows [example neurons](https://arxiv.org/html/2410.21272v2#A2.SS1): one fires on numbers above 100, another on numbers that end in 8 (congruent to 8 mod 10). By those descriptions 226 fits the first and 68 the second. We infer that, because the paper does not show these two tokens.

Then the three heads copy to position 4, the `=`. The paper calls them the [general arithmetic heads](https://arxiv.org/html/2410.21272v2#A2.T2). The full subtraction circuit has six heads, and multiplication needs 20.

## From layer 16, about 200 neurons per layer write the answer

The walk continues at position 4. There the MLPs from layer 16 on write the answer, and a small share of their neurons does the work: ["only 200 neurons (roughly 1.5%) per layer"](https://arxiv.org/html/2410.21272v2#S3.SS1), by the paper's count. A linear probe, a small classifier trained on the model's internal state, [can read the answer with high accuracy only at the last position, starting at layer 16](https://arxiv.org/html/2410.21272v2#S2.SS2).

Take one of those neurons, 24.12439: layer 24, neuron 12439. Its activation is high on [subtraction prompts with results between 150 and 180](https://arxiv.org/html/2410.21272v2#S3.SS2). The paper's introduction describes one heuristic that [raises the logits of the tokens from 150 to 180](https://arxiv.org/html/2410.21272v2#S1) on such prompts. We infer it is this neuron: both passages cite Figure 1 and the same range. That push covers 158 and, by our arithmetic, 30 other integers.

Other heuristics narrow it. `226-68=` is also [associated with the heuristic "op1 ≡ 0 (mod 2)"](https://arxiv.org/html/2410.21272v2#S4.SS2): the first operand, op1, is even. In the paper's words, ["each heuristic only slightly boosts the correct answer logit"](https://arxiv.org/html/2410.21272v2#S4.SS2). Summed, the pushes give token 158 a high probability, and the model outputs it.

The neurons differ by operator. [Roughly 45%](https://arxiv.org/html/2410.21272v2#S3.SS1) of each operator's important neurons are unique to it.

## Five heuristic types, each a rule about an operand or the result

The paper sorts heuristic neurons into five types: range, modulo, pattern, identical operands and multi-result. Each is a rule about the first operand (op1), the second (op2) or the result, with a small grid of parameters. Together they label [91% of the 3,200 top neurons](https://arxiv.org/html/2410.21272v2#S4.SS1) per operator: 200 per layer across 16 layers.

| Type | Fires when | Parameters tried | Operators | Example neuron |
|---|---|---|---|---|
| [Range](https://arxiv.org/html/2410.21272v2#A5) | op1, op2 or the result lies in [a range](https://arxiv.org/html/2410.21272v2#A5) | [length 10, 30, 50 or 100; for ÷, 2, 10 or 100](https://arxiv.org/html/2410.21272v2#A5) | [all four](https://arxiv.org/html/2410.21272v2#A5) | [31.9208](https://arxiv.org/html/2410.21272v2#A10.T4), addition: result in [240, 270] |
| [Modulo](https://arxiv.org/html/2410.21272v2#A5) | op1, op2 or the result [leaves remainder m when divided by n](https://arxiv.org/html/2410.21272v2#A5) | [n from 2 to 9, or 11, 13, 15](https://arxiv.org/html/2410.21272v2#A5) | examples for [+](https://arxiv.org/html/2410.21272v2#A10.T4), [−](https://arxiv.org/html/2410.21272v2#A10.T5), [×](https://arxiv.org/html/2410.21272v2#A10.T6) | [29.1647](https://arxiv.org/html/2410.21272v2#A10.T5), subtraction: result ≡ 0 (mod 8), a multiple of 8 |
| [Pattern](https://arxiv.org/html/2410.21272v2#A5) | the digits of op1, op2 or the result match [a pattern](https://arxiv.org/html/2410.21272v2#A5) | [three digits, zero-padded](https://arxiv.org/html/2410.21272v2#A5) | examples for [all four](https://arxiv.org/html/2410.21272v2#A10) | [31.2919](https://arxiv.org/html/2410.21272v2#A10.T4), addition: result's tens digit is 6 |
| [Identical operands](https://arxiv.org/html/2410.21272v2#A5) | [op1 equals op2](https://arxiv.org/html/2410.21272v2#A5) | none | [tokens raised depend on the operator](https://arxiv.org/html/2410.21272v2#A5) | [30.8806](https://arxiv.org/html/2410.21272v2#A10.T5), subtraction: raises `0` |
| [Multi-result](https://arxiv.org/html/2410.21272v2#A5) | the result is in [a small set of distinct values](https://arxiv.org/html/2410.21272v2#A5) | [sets of 2 to 4](https://arxiv.org/html/2410.21272v2#A5) | [division only](https://arxiv.org/html/2410.21272v2#A5) | [24.9306](https://arxiv.org/html/2410.21272v2#A10.T7), division: result in {1, 2, 7, 8} |

The grid is coarse. The paper says the authors sampled the parameters to cover most cases, ["which causes some inaccuracies"](https://arxiv.org/html/2410.21272v2#A5): a neuron firing for op2 from 105 to 205 gets the label range 100 to 200. One neuron [can match several heuristics](https://arxiv.org/html/2410.21272v2#A6).

## What was measured: one model, four tokens, operands 0 to 300

The main numbers come from one setup: pre-trained Llama3-8B, four-token prompts, single-token numbers and operands from 0 to 300. A cell the paper does not give says "not reported".

| Condition | In the paper |
|---|---|
| Model | [Llama3-8B, pre-trained, not fine-tuned on arithmetic](https://arxiv.org/html/2410.21272v2#S2.SS1) |
| Prompt | [four tokens](https://arxiv.org/html/2410.21272v2#S2.SS1): operand, operator, operand, `=` |
| Operators | addition, subtraction, multiplication, [integer division](https://arxiv.org/html/2410.21272v2#A7) |
| Numbers | [single-token only](https://arxiv.org/html/2410.21272v2#A7): up to 1,000 in the Llama3 models, 520 in Pythia-6.9B and GPT-J |
| Operands | [0 to 300](https://arxiv.org/html/2410.21272v2#A7) |
| Results | [never negative, never above the single-token limit](https://arxiv.org/html/2410.21272v2#A7) |
| Prompts | [100 per operator](https://arxiv.org/html/2410.21272v2#S2.SS1) to find the circuit and 100 to evaluate it, correct completions only; the [faithfulness score](https://arxiv.org/html/2410.21272v2#A7) uses all prompts in the operand range, correct or not |
| Heuristic label | [match score of 0.6 or more](https://arxiv.org/html/2410.21272v2#A6) |
| Larger operands, multi-token numbers, written-out steps | not reported |
| Version | [arXiv v2](https://arxiv.org/html/2410.21272v2), 20 May 2025 |

Two methods produce those rows. The authors found the circuit by [**activation patching**](https://arxiv.org/html/2410.21272v2#S2.SS1): swap one component's activation for the one it has on another prompt (`21+17=` in the paper's example) and measure how far the answer probabilities move. A neuron gets a heuristic's label [by overlap](https://arxiv.org/html/2410.21272v2#A6). Of the k prompts the neuron contributes to most, at least 60% must be among the k prompts the heuristic covers.

## Knockouts: removing a heuristic's neurons breaks its prompts

Two results back the account. The circuit alone keeps most of the model's performance, and zeroing a heuristic's neurons hurts the prompts that heuristic applies to more than other prompts.

**Faithfulness** is the first. It compares the circuit's normalised logit for the correct answer with the full model's, with every component outside the circuit replaced by its mean activation. The circuit [scores 0.96](https://arxiv.org/html/2410.21272v2#S2.SS1) averaged over the four operators. The per-operator table gives [0.97 for addition, 0.98 for subtraction and 0.96 for division with 6 heads each](https://arxiv.org/html/2410.21272v2#A1.T1). Multiplication takes 20 heads and still keeps less: 0.90.

Knockout is the second. For each heuristic the authors took 100 correct prompts [associated with it](https://arxiv.org/html/2410.21272v2#S4.SS2), meaning prompts that meet its condition, and 100 that are not. They set that heuristic's neurons to zero. The paper reports ["an average drop of 29% out of 95% average pre-ablation accuracy"](https://arxiv.org/html/2410.21272v2#S4.SS2) and says the drop is larger on associated prompts. It gives no separate number for each group.

The drop is partial. The paper gives [two reasons](https://arxiv.org/html/2410.21272v2#S4.SS2): some heuristics have low recall, and each prompt relies on several unrelated heuristic types, so the others still push.

A second test works per prompt. Zeroing the top neurons of a prompt's own heuristics cuts accuracy [much more than zeroing the same number from unassociated heuristics](https://arxiv.org/html/2410.21272v2#S4.SS2). The numbers for that test are in the paper's Figure 8, not its text.

## Three more models show the same pattern

The account is not limited to one model, though the main numbers are. The paper repeats the analysis on Llama3-70B, Pythia-6.9B and GPT-J and reports results [similar to Llama3-8B in all three](https://arxiv.org/html/2410.21272v2#A9). Llama3-70B comes closest, with a stronger knockout effect than the other two. The appendix shows these as figures, so we have no numbers to set side by side.

One condition matters when reading across models. The circuit search and the knockouts use only prompts a model completes correctly, and the models differ in how many that is. In the 0-to-300 range, Llama3-8B is right on [97% of addition, 96% of subtraction, 84% of multiplication and 92% of division prompts](https://arxiv.org/html/2410.21272v2#A8.T3). Pythia-6.9B is right on 30% of addition and 4% of subtraction prompts. We infer that, for the smaller models, the finding describes only the prompts they get right, a minority outside division.

## Training builds the bag early and keeps adding to it

The heuristics are not a late shortcut that displaces an earlier algorithm. In Pythia-6.9B, the model with public training checkpoints, they [appear gradually](https://arxiv.org/html/2410.21272v2#S5) from the earliest checkpoint with good arithmetic and stay the main mechanism at every later one.

The authors examined [checkpoints from 23K training steps to the final 143K](https://arxiv.org/html/2410.21272v2#S5), 10K steps apart. They report three findings:

- Heuristic neurons that also exist in the final checkpoint ["account for an average of 79% of the total heuristics' contribution to accuracy at each checkpoint"](https://arxiv.org/html/2410.21272v2#S5).
- The heuristics that do not survive to the end fade, becoming vestigial in the paper's word.
- No competing mechanism shows up: ["ablating 25 heuristic neurons per layer is enough to cause near-zero accuracy in all stages of training"](https://arxiv.org/html/2410.21272v2#S5).

The paper's reading is that models learn these rules early and reinforce them, ["potentially overfitting to early simple strategies"](https://arxiv.org/html/2410.21272v2#S7). That reading rests on one model's checkpoints, and Pythia-6.9B is the model that completes [4% of subtraction prompts](https://arxiv.org/html/2410.21272v2#A8.T3) correctly.

## Wrong answers come from a weak push, not a missing heuristic

When Llama3-8B completes a prompt wrongly, the heuristics are still there. They add too little to the correct token. The paper's conclusion: ["the primary reason for the bag of heuristics failure on certain prompts is poor promotion of correct answer logits"](https://arxiv.org/html/2410.21272v2#S4.SS3).

The authors tested two hypotheses on [50 correctly and 50 incorrectly completed prompts](https://arxiv.org/html/2410.21272v2#S4.SS3).

The first: the bag is too small, so some prompts lack neurons. The data showed the opposite. In their words, ["on average, incorrect prompts have more heuristic neurons associated with them than correct prompts"](https://arxiv.org/html/2410.21272v2#S4.SS3).

The second: heuristics that should fire do not always fire, or their values carry low logits for the right token. That one held. The heuristic neurons' total logit contribution to the correct answer was lower on the failed prompts; the paper calls the gap ["a slight advantage"](https://arxiv.org/html/2410.21272v2#S4.SS3) for correct ones.

`226-68=` shows a heuristic failing to fire, on a prompt the model still gets right. The paper describes a neuron that fires for most prompts with an even first operand, [but not for this one](https://arxiv.org/html/2410.21272v2#S4.SS3).

What the paper does not give here is counts. The comparison is a figure over 100 prompts, with no numbers in the text.

## The paper points to training and architecture, not activation steering

The paper does not test activation steering on arithmetic. It makes one statement, in its conclusion: improving a model's maths ["may require fundamental changes to training and architectures"](https://arxiv.org/html/2410.21272v2#S7) ["rather than post-hoc techniques like activation steering"](https://arxiv.org/html/2410.21272v2#S7).

**Activation steering** changes a model's internal activations while it runs, with no retraining. Turner and colleagues, whom the paper cites, call the approach activation engineering: ["the inference-time modification of activations in order to control (or steer) model outputs"](https://arxiv.org/abs/2308.10248). Their method adds a steering vector during the forward pass.

We infer the reasoning the paper does not spell out. A steering vector shifts the model along one direction. This mechanism offers no single direction for "subtract correctly": the answer comes from about 200 neurons in each of 16 layers, each tied to its own number pattern, and failures are weak pushes spread across them.

What a fix costs is open. The paper proposes no training method and measures none. On training it says only that ["it is unclear if regularization can improve this"](https://arxiv.org/html/2410.21272v2#S7), and leaves that to future research.

## A bag of heuristics is neither an algorithm nor a lookup table

By this paper's account, the model does neither of the two things usually proposed. It ["may not be employing a single, cohesive algorithm"](https://arxiv.org/html/2410.21272v2#S1), and it is not ["memorizing all possible inputs and outputs"](https://arxiv.org/html/2410.21272v2#S1). The conclusion places the mechanism between the two: ["a combination of many memorized rules"](https://arxiv.org/html/2410.21272v2#S7).

The boundary with an algorithm: an algorithm applies the same steps to every pair of operands. Here the set of neurons that fires changes with the operands. The boundary with a lookup table: a table stores one answer per prompt. Neuron 24.12439 fires on [subtractions whose results fall between 150 and 180](https://arxiv.org/html/2410.21272v2#S3.SS2).

Two neighbouring findings are different claims. The paper cites Zhou and colleagues (2024) for the finding that pre-trained models use Fourier-space features for addition, and answers: ["we claim this is only a partial view"](https://arxiv.org/html/2410.21272v2#S6). Other studies show mathematical algorithms emerging for modular addition. The paper says it is [unclear whether those findings extend](https://arxiv.org/html/2410.21272v2#S6) to larger, general-purpose models or to other operators.

The account has limits, which the authors name. They chose heuristic types a human can recognise, and the analysis covers models that [combine digits into one token](https://arxiv.org/html/2410.21272v2#S8). For a model that reads one digit per token, they say the same analysis might reach different conclusions.

## What the mechanism lets you check

First, read any claim about model arithmetic against its conditions. This one covers four-token prompts, single-token numbers and [operands up to 300](https://arxiv.org/html/2410.21272v2#A7). It does not cover long numbers, or prompts where the model writes out its steps.

Second, expect error rates, not exactness, from a prompt like `226-68=`. Inside the measured range Llama3-8B is right on [84% of multiplication prompts](https://arxiv.org/html/2410.21272v2#A8.T3). We infer the practical reading: an answer produced this way is the best-supported candidate, and a wrong one means the pushes were weak, not that a step was skipped.

Third, run it. The authors [published their code](https://github.com/technion-cs-nlp/llm-arithmetic-heuristics) under the MIT licence: a notebook for the main analysis, one for the Pythia-6.9B checkpoints, and scripts for circuit localisation, linear probes and per-neuron analysis.

The optimistic part: at this scale you can open a model's arithmetic, prompt by prompt, down to what each neuron added. Anyone changing training or architecture now has something to measure before and after.

## Sources

- Yaniv Nikankin, Anja Reusch, Aaron Mueller, Yonatan Belinkov, ["Arithmetic Without Algorithms: Language Models Solve Math with a Bag of Heuristics"](https://arxiv.org/html/2410.21272v2), arXiv 2410.21272v2, 20 May 2025; ICLR 2025.
- technion-cs-nlp on GitHub, [llm-arithmetic-heuristics](https://github.com/technion-cs-nlp/llm-arithmetic-heuristics), the paper's official code, MIT licence.
- Alexander Matt Turner, Lisa Thiergart, Gavin Leech, David Udell, Juan J. Vazquez, Ulisse Mini, Monte MacDiarmid, ["Steering Language Models With Activation Engineering"](https://arxiv.org/abs/2308.10248), arXiv 2308.10248.
