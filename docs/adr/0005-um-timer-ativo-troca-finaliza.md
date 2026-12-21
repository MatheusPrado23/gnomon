# ADR-0005 — Um timer ativo; iniciar outro card finaliza o atual

- **Status:** aceito
- **Data:** 2026-12-15

## Contexto
O requisito é "apenas um timer por vez". As opções eram pausar o atual, bloquear a troca ou finalizar o atual.

## Decisão (escolhida pelo usuário)
- Existe **no máximo um timer ativo** (running ou paused) no sistema inteiro.
- Iniciar um card **diferente** **finaliza** o ativo com motivo `switch` e cria um timer novo.
- Iniciar o **mesmo** card pausado = retomar. Mesmo card rodando → erro `ErrAlreadyRunning`.
- A UI pede confirmação antes de trocar ("Iniciar PROJ-2 vai finalizar PROJ-1").
- A invariante é garantida em duas camadas: no caso de uso (`tracker`) e por índice único parcial no banco.

## Consequências
- Nunca existe timer pausado "esquecido" de outro card.
- Voltar a um card finalizado cria um timer novo, ou seja, um worklog separado no futuro.
- O motivo `switch` permite, no futuro, tratar de forma diferente as finalizações implícitas.
