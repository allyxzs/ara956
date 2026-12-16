<p align="center">
  <img src="assets/demo.gif" width="820" alt="Marionete humanoide de madeira balançando pelos fios no palco, ao lado da ficha da tarefa">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Marionete humanoide de madeira com fios e articulações vermelhas">
</p>

<h1 align="center">ARA 956 — Robôs Humanoides</h1>

<p align="center"><em>Robôs com corpo humanoide aprendendo tarefas reais — sem cair no caminho.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Marionete de madeira segurando uma caixa, com a ficha de margens da tarefa da demo">
</p>

> **Simulação rotulada:** o planejamento é um **modelo de brinquedo**
> (equilíbrio geométrico simplificado, humanoide fictício de 55 kg).
> **Sem hardware real** — nenhum robô é comandado, e nada aqui certifica
> segurança de um robô de verdade. Serve para entender o que um
> planejador confere antes de cada passo.

## O que faz

Uma tarefa é uma sequência de passos; cada passo declara onde a projeção
do **centro de massa (COM)** fica dentro do **polígono de apoio** dos pés,
os ângulos das juntas (quadril, joelho, tornozelo, ombro, cotovelo),
velocidade e força. O ARA 956 confere, passo a passo:

- **margem de equilíbrio** — distância do COM à borda do apoio (negativa
  = tomba na simulação; abaixo de 3 cm, alerta);
- **limites de junta** do humanoide fictício;
- **tetos de segurança** simulados de velocidade (1,2 m/s) e força (250 N);
- duração, **energia simulada**, passo crítico e veredito final:
  **seguro**, **atenção** ou **bloqueado**.

## Demo (determinística, offline)

```console
$ ./bin/ara956 demo
ARA 956 — Robôs Humanoides · simulação rotulada: planejamento de brinquedo, sem hardware real
tarefa: pegar caixa de 5 kg da prateleira · carga 5 kg · ref. 2026-12-16
  1. aproximar e alinhar os pés — margem 13.0 cm · ok
  2. inclinar o tronco e alcançar — margem 6.0 cm · ok
  3. fechar as mãos na caixa — margem 4.5 cm · ok
  4. levantar e recuar um passo — margem 23.0 cm · ok
  5. girar e pousar a caixa na mesa — margem 11.0 cm · ok
duração total: 20 s · energia simulada: 1.3306 Wh
margem mínima: 4.5 cm no passo "fechar as mãos na caixa"
veredito: seguro
```

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Margem de equilíbrio por passo e trajetória do centro de massa vista de cima">
</p>

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara956 demo                          # plano determinístico
./bin/ara956 planejar exemplo/tarefa.json  # avalia a tarefa do arquivo
./bin/ara956 grafico assets/grafico.svg    # margens + COM gerados pelo código
./bin/ara956 serve                         # página local (marionete no palco)
make test                                  # vet + testes
make check                                 # testes + gráfico byte a byte + exemplo
```

A página abre em **http://127.0.0.1:9560** — a marionete de madeira
balança pelos fios sob a cortina; escolha a tarefa (caixa, degrau ou a
porta pesada arriscada), ajuste a carga e puxe os fios.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara956", "porta": 9560, ...}` |
| `GET /api/demo` | o plano da demo em JSON |
| `POST /api/planejar` | corpo com a tarefa (`nome`, `massa_carga_kg`, `passos[]`) |

## Testes

9 testes (`go test ./...`) cobrem a margem de equilíbrio (dentro e fora
do apoio), demo segura e determinística com passo crítico, os quatro
bloqueios (COM, junta, velocidade, força), alerta de margem apertada,
validação, gráfico determinístico e o servidor
(health/página/demo/POST/400).

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:9560`, sem rede
externa, sem CDN, sem telemetria. Nenhum dado sai da sua máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. Família ARA 9xx · Inteligência & Pesquisa.
