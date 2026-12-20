# 0009 — ArgoCD entrega, Rancher governa

**Status:** aceita · dezembro de 2026

## Contexto

Rancher e ArgoCD se sobrepõem: o Rancher tem o Fleet para GitOps, e o ArgoCD tem UI de cluster. Usar os
dois para entregar a mesma coisa daria duas fontes da verdade.

## Decisão

- **ArgoCD** é o único caminho de deploy. App-of-apps em `deploy/argocd/`: a aplicação do Carteiro
  (overlay `azure`) e o kube-prometheus-stack. `AppProject` restringe repositório, namespaces e tipos de
  recurso; uma janela de sincronização bloqueia sincronização automática no pico de envio do fim do mês
  (dias 28 a 31, das 8h às 12h).
- **Rancher** importa o AKS (Terraform em `infra/terraform/rancher`) e cuida de acesso e governança:
  projeto com cotas, papéis por grupo, visão do cluster para quem não usa `kubectl`. Nenhum `GitRepo` do Fleet aponta para
  este cluster.

## Consequências

- Deploy e rollback são commits: o GitLab troca a tag no overlay, o ArgoCD aplica; voltar é `git revert`.
- Quem precisa ver o cluster entra pelo Rancher com o grupo do Entra ID, sem credencial de admin.
- Se o Rancher sair do ar, nada para de rodar e deploys continuam; se o ArgoCD sair do ar, o cluster
  continua como está até ele voltar.
