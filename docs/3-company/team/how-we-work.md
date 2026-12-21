# How we work

How a task is taken, built, reviewed and released, and who does each step.

**Nothing is finished yet.** Caller Whale is still being built: no part of it, the apps and the website included, is finished or launched.

## A task, from open to done

```mermaid
flowchart LR
    O["Open<br/>nobody has it"] --> T["Taken<br/>a name in Taken by"]
    T --> B["Built<br/>in the code,<br/>needs work and review"]
    B --> R["In review"]
    R -->|"approved"| D(("Done"))
    R -->|"changes asked"| T
    O -.-> X["Dropped<br/>with the reason"]
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef built fill:#CCFBF1,stroke:#0D9488,color:#134E4A
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
    class B built
    class D good
    class X wait
```

- Every task has an **owner**: the person who answers for that kind of work. Who owns what is on each person's page.
- **Magdy** hands tasks out. Whoever takes one writes their name in **Taken by**.
- **Built is not done.** A built task is in the code and tested, but it still needs work and review before it is done.
- **Two reviews, each with its own column.** A built task's code is first gone through by an AI (Claude): it looks for bugs, fixes what it finds with a test that fails without the fix, records what it found and what it left in the task, and links its pull request in **AI review**. Then a person reviews it and links their pull request or note in **Human review**. A task is done only after the person's review; the AI's review does not replace it, it makes it shorter.

- **Each task is also an issue on GitHub**, with its phase as the milestone and its area, owner and status as labels, so the work can be followed on the project board. The task list is still where a task is changed: after a change to a list is merged, `python tools/github-tasks.py --apply` brings the issues in step. How: [tasks on GitHub](../../2-work/tasks/README.md#on-github).

The task lists are in [tasks in depth](../../2-work/tasks/README.md).

## A change, from a branch to the servers

```mermaid
flowchart LR
    BR["A branch<br/>named for the change"] --> PR["A pull request<br/>into main"]
    PR --> CI{{"CI summary<br/>passes?"}}
    CI -->|"No"| BR
    CI -->|"Yes"| RV["Review<br/>Reem's and Nadra's pre-merge checks;<br/>Ahmed checks their work;<br/>Reem second on Go"]
    RV -->|"changes asked"| BR
    RV -->|"approved"| MG["Merged<br/>Magdy, with a merge commit"]
    MG --> PA{{"Production approval<br/>Mohammed"}}
    PA -->|"rejected"| BR
    PA -->|"approved"| LV(("Live<br/>images put in place;<br/>Magdy watches the servers"))
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef ask fill:#EDE9FE,stroke:#7C3AED,color:#3B0764
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    class CI,PA ask
    class LV good
```

1. Start from an up-to-date `main` and work on a branch named for the change.
2. When the change is done and checked, push the branch and open a pull request into `main`.
3. The **CI summary** check must pass. If it fails, fix it on the branch.
4. Review, then merge with a merge commit.
5. After CI passes on `main`, GitHub builds the container images that changed. They wait for the **production** approval, then the
   server puts them in place. Step by step: [operations](../operations/README.md#how-a-change-reaches-the-servers).
6. The three production branches that are left (desktop app, Grafana, skip engine) are refreshed from the merged `main` with
   `node tools/publish-production.mjs --push`, never by hand.

`main` takes no direct pushes and no force pushes, for anyone. The full rules are in [AGENTS.md](../../../AGENTS.md).

## Who decides

| Decision | Who |
| --- | --- |
| Open decisions, architecture, Go code; carriers; legal and compliance | Mohammed |
| Production approval, go / no-go | Mohammed |
| What is merged | Magdy |
| CRM and website screens | Ahmed answers for them, Reem and Nadra build them together |
| Specs and the API contract | Ahmed |
| Research on the tech (only that) | Mohammed |
| Security reviews | Joe; the dialer's security review is Ahmed's, with Joe |
| Sales and first-line support | JooJoo |

Every kind of work, with who does it, answers for it, is asked and is told, is in the
[RACI chart](../../2-work/plans/project-management/roles.md#the-raci-chart).
