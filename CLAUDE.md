# CLAUDE.md

`strix-core-kit` es lo compartido entre los cores del ERP: un cambio acá es un cambio de contrato para todos. Lo que sirve a cualquier producto vive en `strix-kit` (privado); acá quedan puentes que solo lo reexportan y no crecen. La skill-KB de la org que aplica acá:

- **`strix-contracts`**: contratos entre cores (gRPC, eventos NATS, auth PEP↔PDP,
  identidad de servicio, idempotencia, catálogo de operaciones), CI/CD y despliegue.
  Cargala antes de tocar un `.proto`, `events/catalog.yaml`, `capabilities/catalog.yaml`,
  un workflow de CI o un manifest de gitops. Si cambia un contrato, actualizar su ficha
  en la KB es parte del trabajo (procedimiento en su `SKILL.md`).

Las KB son el mapa, no el territorio: si una página dice algo distinto de `origin/main`,
confiá en el código y corregí la página en el mismo trabajo.

## Si las skills no aparecen en la sesión

No están instaladas en esta PC. Instalalas siguiendo el README de
[Strix-KnowledgeBase](https://github.com/HiveStrix/Strix-KnowledgeBase) y de
[strix-development-documentation-base](https://github.com/HiveStrix/strix-development-documentation-base)
(symlink en `~/.claude/skills/` más el hook `SessionStart` que las mantiene en `main`).
Mientras tanto, leelas directo de GitHub:

```bash
gh api -H "Accept: application/vnd.github.raw" repos/HiveStrix/Strix-KnowledgeBase/contents/SKILL.md
gh api -H "Accept: application/vnd.github.raw" repos/HiveStrix/strix-development-documentation-base/contents/SKILL.md
```
