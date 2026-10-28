import type { FiltroDeResultado, Resultado } from "./api/atendimentos";

// resultado do turno (spec 024, cenários 2-4) na língua do escritório
export const RESULTADOS: Record<Resultado, string> = {
  respondeu: "Respondeu",
  passou: "Passou ao advogado",
  filtrado: "Filtrado",
  falhou: "Falhou",
  em_andamento: "Em andamento",
};

export const FILTROS_DE_RESULTADO: FiltroDeResultado[] = [
  "respondeu",
  "passou",
  "filtrado",
  "falhou",
];

// códigos do veto (api/internal/agente/vetos.go, spec 018 cenário 19) em frase curta de produto
const VETOS: Record<string, string> = {
  atendimento: "fora do automático",
  janela: "janela fechada",
  promessa_juridica: "prometia resultado",
  termo_interno: "usou termo interno",
  repeticao: "repetiu",
  nega_automatico: "negou ser automático",
};
export const nomeDoVeto = (codigo: string) => VETOS[codigo] ?? codigo;

// ferramentas do atendimento (api/internal/agente/ferramentas.go e conhecimento.go)
const FERRAMENTAS: Record<string, string> = {
  responder_cliente: "Responder o cliente",
  passar_ao_humano: "Passar ao advogado",
  ler_horarios_livres: "Ler horários livres",
  marcar_reuniao: "Marcar reunião",
  consultar_conhecimento: "Consultar o material do escritório",
};
export const nomeDaFerramenta = (nome: string) => FERRAMENTAS[nome] ?? nome;

const percentual = new Intl.NumberFormat("pt-BR", { style: "percent", maximumFractionDigits: 0 });
export const formatarParte = (parte: number, total: number) =>
  percentual.format(total === 0 ? 0 : parte / total);

// mensagem sem texto (áudio, imagem) aparece pelo tipo; os tipos são os da caixa (contrato, Mensagem.tipo)
const TIPOS: Record<string, string> = {
  audio: "Áudio",
  imagem: "Imagem",
  video: "Vídeo",
  documento: "Documento",
  figurinha: "Figurinha",
  localizacao: "Localização",
  story_resposta: "Resposta a um story",
  story_mencao: "Menção num story",
  apagada: "Mensagem apagada",
};
export const rotuloDoTipo = (tipo: string) => TIPOS[tipo] ?? "Mensagem que a tela não mostra";
