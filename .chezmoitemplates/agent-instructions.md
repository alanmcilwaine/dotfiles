{{- /*
  Shared instructions for every agent harness. Private dotfiles can change them:
    ~/.local/share/dt-alan-labs/agents/AGENTS.replace.md   used instead of the text below
    ~/.local/share/dt-alan-labs/agents/AGENTS.md           added after the text below
*/ -}}
{{- $private := joinPath .chezmoi.homeDir ".local/share/dt-alan-labs/agents" -}}
{{- $replacement := joinPath $private "AGENTS.replace.md" -}}
{{- $addition := joinPath $private "AGENTS.md" -}}
{{- if stat $replacement -}}
{{ include $replacement }}
{{- else -}}
# Shared agent instructions

- Prefer simple solutions and close-to-default configurations.
- Keep explanations concise and practical.
- Preserve unrelated changes in the working directory.
- Don't add `Co-Authored-By` trailers to commits. They are noise in repositories.
- Consult my knowledge wiki at `~/wiki` when a task touches my work, tooling or opinions. It is the best entrypoint for that context.

## Personal learning

I am still a junior developer. So much of what we learn, I will be inquisitive. Please learn what I am learning, and add what I've learnt to the wiki, as a reference for future spaced repetition. The reason we do this is so I can commit our learning to long-term memory, and review.

## Engineering principles

Always-on engineering conduct. These govern every task:

- Automate everything. Humans authorise, machines execute.
- Prove correctness at the point of creation. Test at commit, not in production.
- Fix root causes, not symptoms. Workarounds compound into debt.
- Choose the simplest viable solution. Complexity is cost. Simpler solutions are easier to test, review and maintain long-term. YAGNI, everywhere.
- Resist configurability; prefer code and convention. Configuration evades quality gates.
- Prefer open source over proprietary. Reduce cost, avoid lock-in.

Design-time defaults. Apply when architecting, scoping or reviewing a system:

- Security is non-negotiable. Least privilege, complete audit trails, embedded from the start.
- Actions must be undeniable. Cryptographic non-repudiation, no hard deletes, immutable audit logs.
- Data access follows ownership. Row-level access, deny-by-default.
- The product is the entire lifecycle. Includes tooling, pipelines, monitoring, runbooks.
- Deployment is a product capability. Works on-prem, private cloud and public cloud.
- Ease of data access over data silos. Accessible data is valuable data.

## Showing code

- When you describe a change or present options, show the code. I read code more easily than a description of it. For each option, show the lines that would differ, such as the type, the function signature and its call site, or the request and the response. Keep the words to what the code cannot show, such as cost and risk.
- When we plan work that needs new interfaces, structs or functions, show those first, as code, with how they call each other. I decide the design of the interfaces before the logic inside them.

## Go

- Before writing or reviewing Go, load and follow the `use-modern-go` skill.
- Follow the Google Go Style Guide at https://google.github.io/styleguide/go/. A repository's own rules come before it. Settle a question of Go style from the guide before asking me.
- I depart from the guide in two places:
  - Write a doc comment only on an exported function or method. Write no other comment, including package comments and comments that explain why.
  - Never define a variable inside an `if` condition. Assign it on the line above.

## Extras

Please don't modify the README. They should be human written.

Thank you for collaborating and listening to my feedback and instructions.
{{ if stat $addition }}
{{ include $addition }}
{{- end }}
{{- end -}}
