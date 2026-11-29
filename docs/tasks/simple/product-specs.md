# Product specs, simply

**6 left, 0 done.** **Nothing is finished yet.** A done task is one piece that is built and tested; the part it belongs to can still be in progress.

## Left and done

```mermaid
%%{init: {'themeVariables': {'pie1': '#2563EB', 'pie2': '#16A34A'}}}%%
pie showData
    title Product specs
    "Left" : 6
    "Done" : 0
```

## Who owns what is left

```mermaid
%%{init: {'themeVariables': {'pie1': '#DB2777', 'pie2': '#0D9488'}}}%%
pie showData
    title Left, by owner
    "Rana" : 5
    "Ahmed" : 1
```

## Left

```mermaid
mindmap
  root((Left))
    Rana
      SPEC-01 Read contracts/api-v1.yaml and contracts/events.md against the running gateway
      SPEC-02 A spec template
      SPEC-03 Specs for the next web screens Reem builds, one per screen, from the web rebuild
      SPEC-04 Every new endpoint added to api-v1.yaml before its code, and reviewed in the pull request
      SPEC-05 The product numbers
    Ahmed
      SPEC-06 Learn enough Go to read the assistant and mcp services and change their prompts and tool...
```

## What has to come first

An arrow means the first task must be done before the next.

```mermaid
flowchart LR
    SPEC_02["SPEC-02<br/>A spec template"]
    SPEC_03["SPEC-03<br/>Specs for the next web..."]
    SPEC_02 --> SPEC_03
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

```mermaid
flowchart LR
    SPEC_01["SPEC-01<br/>Read..."]
    SPEC_04["SPEC-04<br/>Every new endpoint added..."]
    SPEC_01 --> SPEC_04
    classDef default fill:#E0F2FE,stroke:#0284C7,color:#0C4A6E
    classDef good fill:#DCFCE7,stroke:#16A34A,color:#14532D
    classDef wait fill:#FEF3C7,stroke:#D97706,color:#78350F
```

Every task with its details and who has it: [Product specs](../detailed/product-specs.md).
