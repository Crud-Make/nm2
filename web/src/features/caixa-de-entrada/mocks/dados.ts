import type { ConversaResumo, Mensagem } from "@/api/tipos";

const MINUTO = 60_000;
const COLEGA = { id: "0199a1f0-0000-7000-8000-000000000002", nome: "Dr. Paulo" };

function haMinutos(minutos: number, agora: number): string {
  return new Date(agora - minutos * MINUTO).toISOString();
}

type Base = Omit<ConversaResumo, "ultimaMensagemEm" | "aguardandoDesde" | "etiquetas"> & {
  minutos: number;
  esperando?: number;
  etiquetas?: string[];
};

// dois números de exemplo para o filtro "Número" aparecer no modo mock (spec 012, item 14)
export const NUMEROS_WHATSAPP = [
  { id: "0199a1f0-0000-7000-8000-0000000000a1", numeroExibido: "+55 11 4000-0001" },
  { id: "0199a1f0-0000-7000-8000-0000000000a2", numeroExibido: "+55 11 4000-0002" },
];
const [NUMERO_1, NUMERO_2] = NUMEROS_WHATSAPP.map((n) => n.id);
const noSegundoNumero = new Set(["c-beatriz", "c-helena", "c-carlos"]);

// o número de cada conversa do WhatsApp (antiga de índice ímpar no segundo); a do Instagram não tem
export function numeroDaConversa({ id, canal }: Pick<ConversaResumo, "id" | "canal">) {
  if (canal !== "whatsapp") return undefined;
  return noSegundoNumero.has(id) || /^c-antiga-\d*[13579]$/.test(id) ? NUMERO_2 : NUMERO_1;
}

function contato(id: string, nome: string, extra: { telefone?: string; usuario?: string } = {}) {
  return { id: `contato-${id}`, nome, ...extra };
}

const principais: Base[] = [
  {
    id: "c-maria",
    canal: "whatsapp",
    contato: contato("maria", "Maria Souza", { telefone: "+55 11 98765-4321" }),
    previa: "Quanto fica a ação? Preciso saber hoje",
    naoLidas: 2,
    atendimento: "aguardando_humano",
    motivo: "Cliente quer negociar honorários",
    etiquetas: ["Trabalhista", "Urgente"],
    minutos: 3,
    esperando: 3,
  },
  {
    id: "c-rafael",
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
    canal: "whatsapp",
    contato: contato("joao", "João Pereira", { telefone: "+55 11 91234-5678" }),
    previa: "Perfeito, envio o contrato ainda hoje.",
    naoLidas: 0,
    atendimento: "ia",
    etiquetas: ["Despejo", "Urgente"],
    minutos: 25,
  },
  {
    id: "c-beatriz",
    canal: "whatsapp",
    contato: contato("beatriz", "Ana Beatriz Rocha", { telefone: "+55 11 97777-1010" }),
    previa: "Obrigada, doutora!",
    naoLidas: 0,
    atendimento: "humano",
    assumidaPor: { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" },
    etiquetas: ["Trabalhista"],
    minutos: 90,
  },
  {
    id: "c-helena",
    canal: "whatsapp",
    contato: contato("helena", "Helena Duarte", { telefone: "+55 11 95555-2020" }),
    previa: "Por favor, não me mande mais mensagens.",
    naoLidas: 0,
    atendimento: "humano",
    assumidaPor: { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" },
    clienteBloqueado: true,
    minutos: 2000,
  },
  {
    id: "c-carlos",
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
    previa: "Combinado, obrigado!",
    naoLidas: 0,
    atendimento: "ia",
    minutos: 3000 + i * 600,
  }));
}

export function criarConversas(agora = Date.now()): ConversaResumo[] {
  return [...principais, ...antigas()].map(({ minutos, esperando, etiquetas, ...resto }) => ({
    ...resto,
    etiquetas: etiquetas ?? [],
    ultimaMensagemEm: haMinutos(minutos, agora),
    aguardandoDesde: esperando === undefined ? undefined : haMinutos(esperando, agora),
  }));
}

type Rascunho = Omit<Mensagem, "id" | "enviadaEm" | "status"> & {
  minutos: number;
  status?: Mensagem["status"];
};

const cliente = (minutos: number, texto: string | undefined, tipo = "texto"): Rascunho => ({
  direcao: "recebida",
  autor: "cliente",
  tipo,
  texto,
  minutos,
});
const ia = (minutos: number, texto: string): Rascunho => ({
  direcao: "enviada",
  autor: "ia",
  tipo: "texto",
  texto,
  minutos,
  status: "lida",
});
const humano = (minutos: number, texto: string, nome: string): Rascunho => ({
  direcao: "enviada",
  autor: "humano",
  autorNome: nome,
  tipo: "texto",
  texto,
  minutos,
  status: "entregue",
});

type Midia = NonNullable<Mensagem["midia"]>;

// os arquivos destes exemplos saem de mocks/midias.ts, pelo mime
const midia = (mime: string, tamanho: number, extra: Partial<Midia> = {}): Midia => ({
  disponivel: true,
  mime,
  tamanho,
  ...extra,
});
const PDF = "application/pdf";

const historicos: Record<string, Rascunho[]> = {
  "c-maria": [
    cliente(30, "Boa tarde! Fui demitida e não recebi a rescisão."),
    ia(29, "Boa tarde, Maria! Sinto muito. Você tem a carteira de trabalho e o termo de rescisão?"),
    {
      ...cliente(20, "Tenho sim, segue a foto", "imagem"),
      midia: midia("image/svg+xml", 48_213, { legenda: "Tenho sim, segue a foto" }),
    },
    ia(19, "Recebi, obrigado. Pelo que você contou, cabe uma ação trabalhista."),
    cliente(4, "Quanto fica a ação? Preciso saber hoje"),
  ],
  "c-rafael": [
    cliente(60, undefined, "story_resposta"),
    ia(59, "Oi, Rafael! Que bom que gostou do conteúdo. Posso ajudar com algo?"),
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
    { ...cliente(29, undefined, "audio"), midia: midia("audio/wav", 32_044, { voz: true }) },
    {
      ...cliente(28, undefined, "video"),
      midia: midia("video/mp4", 4_200_000, { disponivel: false }),
    },
    ia(26, "Recebido! Um advogado analisa e retorna até amanhã."),
    cliente(25, "Perfeito, envio o contrato ainda hoje."),
  ],
  "c-beatriz": [
    cliente(200, "A audiência foi remarcada?"),
    humano(120, "Foi para quinta às 14h. Leve RG e carteira de trabalho.", "Ana Lima"),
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
