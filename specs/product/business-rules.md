# Regras de negócio

## Produtos

- Código e descrição são obrigatórios.
- Código é único.
- Saldo inicial não pode ser negativo.
- Saldo nunca pode ficar negativo.
- Toda alteração de saldo gera um movimento imutável.

## Notas

- A numeração é sequencial.
- Uma nota nasce `OPEN`.
- Uma nota `OPEN` com processamento `IDLE` pode receber itens.
- Depois da primeira tentativa de fechamento, os itens permanecem imutáveis para preservar a idempotência.
- Cada item possui produto e quantidade positiva.
- Uma nota precisa ter ao menos um item para ser fechada.
- Uma nota fechada é imutável e nunca retorna para aberta.

## Fechamento

- Apenas uma nota aberta pode iniciar fechamento.
- Todos os itens são consumidos de forma atômica.
- Falta de saldo em qualquer item rejeita todo o consumo.
- Repetir o mesmo comando não duplica a baixa.
- A nota só fica `CLOSED` depois da confirmação do estoque.
- A impressão só fica disponível depois do fechamento.
