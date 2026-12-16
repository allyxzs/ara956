package main

// Núcleo do ARA 956 — Robôs Humanoides.
//
// Planejamento de tarefa SIMULADO e ROTULADO: cada passo declara onde o
// centro de massa (COM) projetado fica dentro do polígono de apoio dos
// pés, os ângulos das juntas e velocidade/força. O avaliador confere
// margem de equilíbrio, limites de junta e tetos de segurança, e emite
// veredito seguro / atenção / bloqueado. Sem hardware real: nenhum robô
// é comandado, os números são de brinquedo para estudo.

import (
	"fmt"
	"math"
)

const Rotulo = "simulação rotulada: planejamento de brinquedo, sem hardware real"
const DataReferencia = "2026-12-16"
const MassaRoboKg = 55.0 // humanoide fictício

// Limites de junta em graus (mín, máx) do humanoide fictício.
var LimitesJunta = map[string][2]float64{
	"quadril":   {-30, 120},
	"joelho":    {0, 135},
	"tornozelo": {-40, 40},
	"ombro":     {-180, 180},
	"cotovelo":  {0, 150},
}

const (
	VelocidadeMaxMS = 1.2   // teto de segurança simulado
	ForcaMaxN       = 250.0 // teto de segurança simulado
	MargemAtencaoCm = 3.0   // abaixo disso, equilíbrio apertado
)

type Juntas struct {
	Quadril   float64 `json:"quadril"`
	Joelho    float64 `json:"joelho"`
	Tornozelo float64 `json:"tornozelo"`
	Ombro     float64 `json:"ombro"`
	Cotovelo  float64 `json:"cotovelo"`
}

func (j Juntas) mapa() map[string]float64 {
	return map[string]float64{
		"quadril": j.Quadril, "joelho": j.Joelho, "tornozelo": j.Tornozelo,
		"ombro": j.Ombro, "cotovelo": j.Cotovelo,
	}
}

type Passo struct {
	Nome                string  `json:"nome"`
	DuracaoS            float64 `json:"duracao_s"`
	ComXCm              float64 `json:"com_x_cm"` // lateral, 0 = centro do apoio
	ComYCm              float64 `json:"com_y_cm"` // frente/trás, 0 = centro
	ApoioLarguraCm      float64 `json:"apoio_largura_cm"`
	ApoioProfundidadeCm float64 `json:"apoio_profundidade_cm"`
	Juntas              Juntas  `json:"juntas"`
	VelocidadeMS        float64 `json:"velocidade_ms"`
	ForcaN              float64 `json:"forca_n"`
}

type Tarefa struct {
	Nome         string  `json:"nome"`
	MassaCargaKg float64 `json:"massa_carga_kg"`
	Passos       []Passo `json:"passos"`
}

type AvaliacaoPasso struct {
	Nome      string   `json:"nome"`
	MargemCm  float64  `json:"margem_equilibrio_cm"`
	Estavel   bool     `json:"estavel"`
	Alertas   []string `json:"alertas"`
	Bloqueios []string `json:"bloqueios"`
	EnergiaWh float64  `json:"energia_wh"`
}

type Plano struct {
	Agente         string           `json:"agente"`
	Nome           string           `json:"nome"`
	Rotulo         string           `json:"rotulo"`
	DataReferencia string           `json:"data_referencia"`
	Tarefa         string           `json:"tarefa"`
	MassaCargaKg   float64          `json:"massa_carga_kg"`
	Passos         []AvaliacaoPasso `json:"passos"`
	DuracaoTotalS  float64          `json:"duracao_total_s"`
	EnergiaTotalWh float64          `json:"energia_total_wh"`
	MargemMinimaCm float64          `json:"margem_minima_cm"`
	PassoCritico   string           `json:"passo_critico"`
	Veredito       string           `json:"veredito"` // seguro | atenção | bloqueado
	Leitura        string           `json:"leitura"`
}

func arred(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// MargemEquilibrio: distância do COM projetado à borda do polígono de
// apoio (negativa = COM fora do apoio, robô tomba na simulação).
func MargemEquilibrio(p Passo) float64 {
	mx := p.ApoioLarguraCm/2 - math.Abs(p.ComXCm)
	my := p.ApoioProfundidadeCm/2 - math.Abs(p.ComYCm)
	return math.Min(mx, my)
}

func validarTarefa(t Tarefa) error {
	if t.Nome == "" {
		return fmt.Errorf("tarefa precisa de nome")
	}
	if t.MassaCargaKg < 0 || t.MassaCargaKg > 100 {
		return fmt.Errorf("massa_carga_kg precisa estar entre 0 e 100")
	}
	if len(t.Passos) == 0 {
		return fmt.Errorf("tarefa precisa de pelo menos um passo")
	}
	for _, p := range t.Passos {
		if p.Nome == "" || p.DuracaoS <= 0 {
			return fmt.Errorf("passo precisa de nome e duracao_s > 0")
		}
		if p.ApoioLarguraCm <= 0 || p.ApoioProfundidadeCm <= 0 {
			return fmt.Errorf("passo %q: apoio precisa ser > 0", p.Nome)
		}
		if p.VelocidadeMS < 0 || p.ForcaN < 0 {
			return fmt.Errorf("passo %q: velocidade/força não podem ser negativas", p.Nome)
		}
	}
	return nil
}

func AvaliarPasso(p Passo, massaCargaKg float64) AvaliacaoPasso {
	margem := MargemEquilibrio(p)
	av := AvaliacaoPasso{
		Nome: p.Nome, MargemCm: arred(margem, 2), Estavel: margem > 0,
		Alertas: []string{}, Bloqueios: []string{},
	}
	if margem <= 0 {
		av.Bloqueios = append(av.Bloqueios,
			fmt.Sprintf("COM fora do polígono de apoio (margem %.1f cm): tomba na simulação", margem))
	} else if margem < MargemAtencaoCm {
		av.Alertas = append(av.Alertas,
			fmt.Sprintf("margem de equilíbrio apertada: %.1f cm", margem))
	}
	// ordem fixa para saída determinística
	for _, nome := range []string{"quadril", "joelho", "tornozelo", "ombro", "cotovelo"} {
		angulo := p.Juntas.mapa()[nome]
		lim := LimitesJunta[nome]
		if angulo < lim[0] || angulo > lim[1] {
			av.Bloqueios = append(av.Bloqueios,
				fmt.Sprintf("junta %s em %.0f° fora do limite [%.0f°, %.0f°]", nome, angulo, lim[0], lim[1]))
		}
	}
	if p.VelocidadeMS > VelocidadeMaxMS {
		av.Bloqueios = append(av.Bloqueios,
			fmt.Sprintf("velocidade %.2f m/s acima do teto de segurança %.1f m/s", p.VelocidadeMS, VelocidadeMaxMS))
	}
	if p.ForcaN > ForcaMaxN {
		av.Bloqueios = append(av.Bloqueios,
			fmt.Sprintf("força %.0f N acima do teto de segurança %.0f N", p.ForcaN, ForcaMaxN))
	}
	if massaCargaKg > 20 {
		av.Alertas = append(av.Alertas, "carga pesada para o humanoide fictício (>20 kg)")
	}
	// energia de brinquedo: base eletrônica + trabalho força×velocidade
	potenciaW := 180.0 + p.ForcaN*p.VelocidadeMS + massaCargaKg*4
	av.EnergiaWh = arred(potenciaW*p.DuracaoS/3600, 4)
	return av
}

func Planejar(t Tarefa) (Plano, error) {
	if err := validarTarefa(t); err != nil {
		return Plano{}, err
	}
	plano := Plano{
		Agente: "ara956", Nome: "Robôs Humanoides", Rotulo: Rotulo,
		DataReferencia: DataReferencia, Tarefa: t.Nome,
		MassaCargaKg: t.MassaCargaKg, MargemMinimaCm: math.Inf(1),
	}
	temAlerta, temBloqueio := false, false
	for _, p := range t.Passos {
		av := AvaliarPasso(p, t.MassaCargaKg)
		plano.Passos = append(plano.Passos, av)
		plano.DuracaoTotalS += p.DuracaoS
		plano.EnergiaTotalWh += av.EnergiaWh
		if av.MargemCm < plano.MargemMinimaCm {
			plano.MargemMinimaCm = av.MargemCm
			plano.PassoCritico = p.Nome
		}
		temAlerta = temAlerta || len(av.Alertas) > 0
		temBloqueio = temBloqueio || len(av.Bloqueios) > 0
	}
	plano.EnergiaTotalWh = arred(plano.EnergiaTotalWh, 4)
	plano.DuracaoTotalS = arred(plano.DuracaoTotalS, 2)
	switch {
	case temBloqueio:
		plano.Veredito = "bloqueado"
		plano.Leitura = "Plano bloqueado na simulação: corrija os bloqueios antes de qualquer ensaio — nenhum robô real foi comandado."
	case temAlerta:
		plano.Veredito = "atenção"
		plano.Leitura = "Plano executável na simulação, mas com margens apertadas: o passo crítico manda no risco."
	default:
		plano.Veredito = "seguro"
		plano.Leitura = "Plano seguro na simulação: COM dentro do apoio, juntas e tetos respeitados em todos os passos."
	}
	return plano, nil
}

// TarefaDemo: pegar uma caixa de 5 kg da prateleira (fictícia, fixa).
func TarefaDemo() Tarefa {
	return Tarefa{
		Nome: "pegar caixa de 5 kg da prateleira", MassaCargaKg: 5,
		Passos: []Passo{
			{Nome: "aproximar e alinhar os pés", DuracaoS: 4, ComXCm: 1, ComYCm: 2,
				ApoioLarguraCm: 44, ApoioProfundidadeCm: 30,
				Juntas:       Juntas{Quadril: 8, Joelho: 12, Tornozelo: 4, Ombro: 20, Cotovelo: 30},
				VelocidadeMS: 0.5, ForcaN: 40},
			{Nome: "inclinar o tronco e alcançar", DuracaoS: 3, ComXCm: 2, ComYCm: 9,
				ApoioLarguraCm: 44, ApoioProfundidadeCm: 30,
				Juntas:       Juntas{Quadril: 42, Joelho: 18, Tornozelo: 10, Ombro: 95, Cotovelo: 25},
				VelocidadeMS: 0.3, ForcaN: 80},
			{Nome: "fechar as mãos na caixa", DuracaoS: 2, ComXCm: 2, ComYCm: 10.5,
				ApoioLarguraCm: 44, ApoioProfundidadeCm: 30,
				Juntas:       Juntas{Quadril: 45, Joelho: 20, Tornozelo: 11, Ombro: 100, Cotovelo: 35},
				VelocidadeMS: 0.1, ForcaN: 120},
			{Nome: "levantar e recuar um passo", DuracaoS: 5, ComXCm: -3, ComYCm: 4,
				ApoioLarguraCm: 52, ApoioProfundidadeCm: 58,
				Juntas:       Juntas{Quadril: 25, Joelho: 30, Tornozelo: 6, Ombro: 55, Cotovelo: 70},
				VelocidadeMS: 0.4, ForcaN: 160},
			{Nome: "girar e pousar a caixa na mesa", DuracaoS: 6, ComXCm: 4, ComYCm: 6,
				ApoioLarguraCm: 46, ApoioProfundidadeCm: 34,
				Juntas:       Juntas{Quadril: 15, Joelho: 14, Tornozelo: 5, Ombro: 70, Cotovelo: 55},
				VelocidadeMS: 0.35, ForcaN: 140},
		},
	}
}

func Demo() Plano {
	plano, err := Planejar(TarefaDemo())
	if err != nil {
		panic(err)
	}
	return plano
}
