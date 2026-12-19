import type { ConversaResumo, Mensagem } from "@/api/tipos";

import { AGENTE_LOCACAO, AGENTE_TRABALHISTA } from "./agentes";
import { cliente, humano, ia, midia, PDF, type Rascunho } from "./rascunhos";

const MINUTO = 60_000;
const COLEGA = {
  id: "0199a1f0-0000-7000-8000-000000000002",
  nome: "Dr. Paulo",
};

function haMinutos(minutos: number, agora: number): string {
  return new Date(agora - minutos * MINUTO).toISOString();
}

// `ha`: minutos desde a última mensagem real (ou desde o fim da reunião)
type Base = Omit<
  ConversaResumo,
  | "ultimaMensagemEm"
  | "aguardandoDesde"
  | "etiquetas"
  | "parada"
  | "fixada"
  | "favorita"
  | "silenciada"
  | "arquivada"
  | "naoLida"
> & {
  minutos: number;
  esperando?: number;
  etiquetas?: string[];
  parada?: Omit<NonNullable<ConversaResumo["parada"]>, "desde"> & {
    ha: number;
  };
};
function contato(
  id: string,
  nome: string,
  extra: { telefone?: string; usuario?: string; cpfFinal?: string } = {},
) {
  return { id: `contato-${id}`, nome, ...extra };
}

const principais: Base[] = [
  {
    id: "c-maria",
    tipoContato: "lead",
    canal: "whatsapp",
    contato: contato("maria", "Maria Souza", { telefone: "+55 11 98765-4321" }),
    previa: "Quanto fica a ação? Preciso saber hoje",
    naoLidas: 2,
    atendimento: "aguardando_humano",
    motivo: "Cliente quer negociar honorários",
    etiquetas: ["Trabalhista", "Urgente"],
    agente: AGENTE_TRABALHISTA,
    minutos: 3,
    esperando: 3,
  },
  {
    id: "c-rafael",
    tipoContato: "lead",
    canal: "instagram",
    contato: contato("rafael", "Rafael Costa", { usuario: "rafa.costa" }),
    previa: "Quero falar com um advogado, por favor",
    naoLidas: 1,
    atendimento: "aguardando_humano",
    motivo: "Cliente pediu para falar com uma pessoa",
    etiquetas: ["Consulta"],
    minutos: 18,
    esperando: 40,
  },
  {
    id: "c-joao",
    tipoContato: "cliente",
    canal: "whatsapp",
    contato: contato("joao", "João Pereira", {
      telefone: "+55 11 91234-5678",
      cpfFinal: "25",
    }),
    previa: "Perfeito, envio o contrato ainda hoje.",
    naoLidas: 0,
    atendimento: "ia",
    etiquetas: ["Despejo", "Urgente"],
    agente: AGENTE_LOCACAO,
    minutos: 25,
  },
  {
    id: "c-beatriz",
    tipoContato: "cliente",
    canal: "whatsapp",
    contato: contato("beatriz", "Ana Beatriz Rocha", {
      telefone: "+55 11 97777-1010",
    }),
    previa: "Obrigada, doutora!",
    naoLidas: 0,
    atendimento: "humano",
    assumidaPor: {
      id: "0199a1f0-0000-7000-8000-000000000001",
      nome: "Ana Lima",
    },
    etiquetas: ["Trabalhista"],
    minutos: 90,
  },
  {
    id: "c-helena",
    tipoContato: "cliente",
    canal: "whatsapp",
    contato: contato("helena", "Helena Duarte", {
      telefone: "+55 11 95555-2020",
    }),
    previa: "Por favor, não me mande mais mensagens.",
    naoLidas: 0,
    atendimento: "humano",
    assumidaPor: {
      id: "0199a1f0-0000-7000-8000-000000000001",
      nome: "Ana Lima",
    },
    clienteBloqueado: true,
    minutos: 2000,
    parada: {
      faixa: "em_risco",
      vez: "escritorio",
      motivo: "silencio",
      ha: 2000,
    },
  },
  {
    id: "c-carlos",
    tipoContato: "lead",
    canal: "whatsapp",
    contato: contato("carlos", "", { telefone: "+55 21 99876-1234" }),
    previa: "[Localização]",
    naoLidas: 0,
    atendimento: "humano",
    assumidaPor: COLEGA,
    minutos: 300,
  },
  {
    id: "c-ig",
    tipoContato: "lead",
    canal: "instagram",
    contato: contato("ig", ""),
    previa: "[Mencionou o escritório num story]",
    naoLidas: 3,
    atendimento: "ia",
    minutos: 1500,
  },
];

// conversas antigas só para a lista ter mais de uma página (30 por página)
function antigas(): Base[] {
  return Array.from({ length: 34 }, (_, i) => ({
    id: `c-antiga-${i}`,
    canal: i % 3 === 0 ? "instagram" : "whatsapp",
    contato: contato(`antiga-${i}`, `Cliente ${i + 1}`, {
      telefone: `+55 11 90000-${String(1000 + i)}`,
    }),
    tipoContato: i % 2 === 0 ? "cliente" : "lead",
    previa: "Combinado, obrigado!",
    naoLidas: 0,
    atendimento: "ia",
    minutos: 3000 + i * 600,
    parada: paradasAntigas[i],
  }));
}

// uma crítica com a vez do cliente e uma reunião que passou sem retorno; as demais ficam em dia
const paradasAntigas: Partial<Record<number, Base["parada"]>> = {
  1: {
    faixa: "critica",
    vez: "escritorio",
    motivo: "reuniao_sem_retorno",
    ha: 2000,
  },
  3: { faixa: "critica", vez: "cliente", motivo: "silencio", ha: 4800 },
};

export function criarConversas(agora = Date.now()): ConversaResumo[] {
  return [...principais, ...antigas()].map(
    ({ minutos, esperando, etiquetas, parada, ...resto }) => ({
      ...resto,
      fixada: false,
      favorita: false,
      silenciada: false,
      arquivada: false,
      naoLida: false,
      etiquetas: etiquetas ?? [],
      ultimaMensagemEm: haMinutos(minutos, agora),
      aguardandoDesde:
        esperando === undefined ? undefined : haMinutos(esperando, agora),
      parada: parada && {
        ...parada,
        ha: undefined,
        desde: haMinutos(parada.ha, agora),
      },
    }),
  );
}

const historicos: Record<string, Rascunho[]> = {
  "c-maria": [
    cliente(30, "Boa tarde! Fui demitida e não recebi a rescisão."),
    ia(
      29,
      "Boa tarde, Maria! Sinto muito. Você tem a carteira de trabalho e o termo de rescisão?",
    ),
    {
      ...cliente(20, "Tenho sim, segue a foto", "imagem"),
      midia: midia("image/svg+xml", 48_213, {
        legenda: "Tenho sim, segue a foto",
      }),
    },
    ia(
      19,
      "Recebi, obrigado. Pelo que você contou, cabe uma ação trabalhista.",
    ),
    cliente(4, "Quanto fica a ação? Preciso saber hoje"),
  ],
  "c-rafael": [
    cliente(60, undefined, "story_resposta"),
    ia(
      59,
      "Oi, Rafael! Que bom que gostou do conteúdo. Posso ajudar com algo?",
    ),
    cliente(41, "Quero falar com um advogado, por favor"),
  ],
  "c-joao": [
    cliente(40, "Vocês atendem despejo?"),
    ia(39, "Atendemos, sim. Pode me mandar o contrato de aluguel?"),
    {
      ...cliente(30, undefined, "documento"),
      midia: midia(PDF, 245_760, { nomeArquivo: "contrato.pdf" }),
      reacao: "👍",
    },
    {
      ...cliente(29, undefined, "audio"),
      midia: midia("audio/wav", 32_044, { voz: true }),
    },
    {
      ...cliente(28, undefined, "video"),
      midia: midia("video/mp4", 4_200_000, { disponivel: false }),
    },
    ia(26, "Recebido! Um advogado analisa e retorna até amanhã."),
    cliente(25, "Perfeito, envio o contrato ainda hoje."),
  ],
  "c-beatriz": [
    cliente(200, "A audiência foi remarcada?"),
    humano(
      120,
      "Foi para quinta às 14h. Leve RG e carteira de trabalho.",
      "Ana Lima",
    ),
    {
      ...humano(119, "", "Ana Lima"),
      tipo: "documento",
      texto: undefined,
      status: "lida",
      midia: midia(PDF, 1_572_864, { nomeArquivo: "intimacao-audiencia.pdf" }),
    },
    {
      ...humano(118, "", "Ana Lima"),
      tipo: "audio",
      texto: undefined,
      status: "tocada",
      midia: midia("audio/wav", 32_044, { voz: true }),
    },
    {
      ...humano(117, "Segue o endereço do fórum: Av. Brasil, 1000", "Ana Lima"),
      status: "falhou",
      erro: "a Meta não respondeu a tempo",
    },
    cliente(90, "Obrigada, doutora!"),
  ],
  "c-carlos": [
    cliente(320, "Quanto custa uma consulta?"),
    cliente(310, undefined, "apagada"),
    cliente(300, undefined, "localizacao"),
    cliente(299, undefined, "enquete_nova"),
  ],
  "c-ig": Array.from({ length: 70 }, (_, i) =>
    i % 2 === 0
      ? cliente(1570 - i, `Mensagem ${i + 1} do cliente`)
      : ia(1570 - i, `Resposta automática ${i + 1}`),
  ),
};

// da mais recente para a mais antiga, como a API devolve
export function criarMensagens(agora = Date.now()): Map<string, Mensagem[]> {
  return new Map(
    Object.entries(historicos).map(([id, rascunhos]) => [
      id,
      rascunhos
        .map(({ minutos, status, ...resto }, i) => ({
          ...resto,
          id: `${id}-m${i}`,
          status: status ?? "recebida",
          enviadaEm: haMinutos(minutos, agora),
        }))
        .toReversed(),
    ]),
  );
}
