# DeployHub

Publicação local de sites estáticos com retorno à versão anterior.

Versão inicial para demonstração local com dados fictícios. Requer Go 1.24.

## Executar

```sh
go run . publish demo/v1
go run . publish demo/v2
go run . rollback
```

Confira .deployhub/current/index.html. Depois do rollback, a versão ativa volta a ser v1.

## Como funciona

O programa copia uma pasta com index.html para uma área temporária, recusa links simbólicos e mantém duas versões. Cada publicação substitui a cópia anterior em .deployhub/previous. Use apenas builds confiáveis em pasta separada. Execute uma operação por vez. A troca pode ter uma breve janela de indisponibilidade.

## Verificar

```sh
go test ./...
go vet ./...
```

## Próxima etapa

Adicionar histórico por hash, travamento entre processos e integração com CI.
