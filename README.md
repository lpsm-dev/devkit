# DevKit

DevKit reúne manutenção de imagens, repositórios GitLab, documentação Markdown e GitLab CI em um binário Go com Cobra.

## 1. Instale e use

Execute o script para compilar `devkit` e criar links para os comandos antigos em `~/.local/bin`. Para testar em outro diretório, passe o destino como argumento.

```sh
sh scripts/install-local.sh
```

| Comando antigo | Comando no DevKit |
|---|---|
| `drprune gh images --untagged --dry-run` | `devkit registry prune gh images --untagged --dry-run` |
| `gitlabrc --namespace equipe --tree` | `devkit gitlab clone --namespace equipe --tree` |
| `gtoc generate README.md --dry-run` | `devkit docs toc generate README.md --dry-run` |
| `lint --values values.yml` | `devkit gitlab ci lint --values values.yml` |
| `gitlab-ci-lint --file .gitlab-ci.yml --endpoint URL` | `devkit gitlab ci lint --file .gitlab-ci.yml --endpoint URL` |

Use `--help` em qualquer comando. Em Windows, uma cópia do executável com o nome antigo e a extensão `.exe` ativa a mesma interface.

## 2. Credenciais e execução

- **Registry.** Use `GH_TOKEN`, `GH_USERNAME` e `GH_CONTAINER`. Confira candidatos com `--dry-run` antes de executar uma remoção. Os comandos `gh insights` e `gl insights` continuam disponíveis. `gl images` continua exibindo a mensagem da operação pendente no original.
- **GitLab.** Use `GITLAB_TOKEN` com `GITLAB_URL` para listar e clonar. `GITLAB_CLONE_METHOD` escolhe HTTPS ou SSH, e o Git usa seu próprio mecanismo de credenciais para clone e fetch. O alias `gitlabrc` prefere `main` e `master`, como no original. `devkit gitlab clone` usa a branch padrão do projeto. `--tree`, `--dry-run` e `--instance-totals` consultam a API sem clonar.
- **CI.** Use `GITLAB_TOKEN` com `GITLAB_ENDPOINT` ou `GITLAB_URL`. Informe `--project` junto à URL base ou passe o endpoint completo de lint. O comando envia o YAML à instância indicada. Use `--values` ou `VALUES` para selecionar um arquivo de configuração. Se encontrar um `values.yml` implícito, o comando legado pede seleção explícita. Isso evita que um arquivo do projeto escolha o destino do token ou o YAML a enviar. A interface legada mantém a saída bem-sucedida para um resultado de lint inválido, enquanto `devkit gitlab ci lint` retorna falha nesse caso.
- **Documentação.** `generate` e `analyze` mantêm as ações e opções do `gtoc`. `gtoc upgrade` procura uma release do DevKit. O instalador de upgrade exige o checksum publicado antes de substituir o binário.

## 3. Código e verificação

O comando principal monta a árvore Cobra a partir dos pacotes de registry, Markdown e GitLab. O nome do executável seleciona a interface antiga. O cliente HTTP compartilhado de GitLab não segue redirecionamentos e não envia credenciais ao subprocesso do Git.

| Origem | Revisão importada |
|---|---|
| [drprune](https://github.com/lpsm-dev/drprune/tree/8f36bb0d6c0df0be8a6422115c76ecfd124bbf27) | `8f36bb0` |
| [gtoc](https://github.com/lpsm-dev/gtoc/tree/0adc4a8e9b410e3bf22c514eda8a0083025ae877) | `0adc4a8` |
| [gitlabrc](https://github.com/lpsm-dev/gitlabrc/tree/feb2ecbd39c673f705d95ba78d81d6be289c3385) | `feb2ecb` |
| [gitlab-ci-lint](https://github.com/lpsm-dev/gitlab-ci-lint/tree/24a573c95dcfa85e431e6e894e20b5f5c7cb3b0d) | `24a573c` |

Para instalar os hooks e entender o gate de entrega, veja [o guia de contribuição](CONTRIBUTING.md). Consulte [as licenças das origens](licenses/) antes de redistribuir. Use `task check` para validar a compilação, o `go vet`, a suíte com detector de corridas e os testes dos nomes antigos. Depois de instalar uma nova versão, rode `sh scripts/test-compatibility.sh` na revisão instalada e compare a prévia de TOC e a árvore de um grupo GitLab de teste com a versão anterior. Em caso de regressão, volte ao binário anterior ou ao checkout arquivado.
