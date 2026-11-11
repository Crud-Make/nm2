import type { Agente, Papel, VersaoAgente } from "../api/agentes";
import type { NumerosDoAgente } from "../api/cadastro";

// só nos agentes criados (spec 029)
export interface CadastroDoMock {
  id: string;
  nome: string;
  assunto: string;
  exemplos: string[];
  numeros: NumerosDoAgente;
  arquivadoEm?: string;
}

// o que o mock guarda por papel; o Agente da API sai daqui (montarAgente)
export interface EstadoDoPapel {
  papel: Papel;
  cadastro?: CadastroDoMock;
  ligado: boolean;
  modoAssistido?: boolean;
  palavrasDoNicho: string[];
  // a mais nova primeiro, como a API devolve
  versoes: VersaoAgente[];
}

// as primeiras da lista do nicho (back/nicho/advocacia/palavras.txt)
const PALAVRAS_DO_NICHO = ["audiência", "intimação", "citação", "prazo para responder", "liminar"];

const versaoDoSistema = (instrucoes: string): VersaoAgente => ({
  numero: 1,
  status: "publicada",
  instrucoes,
  palavras: [],
  criadaEm: "2026-10-01T12:00:00Z",
  publicadaEm: "2026-10-01T12:00:00Z",
  vetosPorTipo: [],
});

// escritório novo: os papéis desligados, versão 1 do sistema (spec 018, cenário 26)
export function estadoInicial(): EstadoDoPapel[] {
  return [
    {
      papel: "atendimento",
      ligado: false,
      palavrasDoNicho: PALAVRAS_DO_NICHO,
      versoes: [versaoDoSistema("Instruções de exemplo do atendimento (modo de exemplo).")],
    },
    {
      papel: "operador",
      ligado: false,
      palavrasDoNicho: [],
      versoes: [
        versaoDoSistema("Instruções de exemplo da organização da ficha (modo de exemplo)."),
      ],
    },
    {
      papel: "leitor_movimentacoes",
      ligado: false,
      palavrasDoNicho: [],
      versoes: [versaoDoSistema("Instruções de exemplo do leitor (modo de exemplo).")],
    },
    {
      papel: "aviso_cliente",
      ligado: false,
      palavrasDoNicho: [],
      versoes: [versaoDoSistema("Instruções de exemplo do aviso ao cliente (modo de exemplo).")],
    },
  ];
}

export const TODOS_OS_NUMEROS: NumerosDoAgente = { todos: true, numeros: [], instagram: true };

// nasce desligado, com a versão 1 do nicho (spec 029, cenário 1)
export function novoCriado(cadastro: CadastroDoMock, instrucoes: string): EstadoDoPapel {
  return {
    papel: "criado",
    cadastro,
    ligado: false,
    palavrasDoNicho: PALAVRAS_DO_NICHO,
    versoes: [versaoDoSistema(instrucoes)],
  };
}

// os mesmos ids das conversas de exemplo da caixa: o filtro "Agente" bate no modo mock
export function criadosDeExemplo(): EstadoDoPapel[] {
  const exemplo = (id: string, nome: string, assunto: string) =>
    novoCriado(
      {
        id,
        nome,
        assunto,
        exemplos: [`Exemplo 1 de ${nome}`, `Exemplo 2 de ${nome}`, `Exemplo 3 de ${nome}`],
        numeros: TODOS_OS_NUMEROS,
      },
      `Instruções de exemplo de ${nome} (modo de exemplo).`,
    );
  return [
    exemplo(
      "0199a1f0-0000-7000-8000-0000000000b1",
      "Trabalhista",
      "Demissão, verbas e horas extras (exemplo)",
    ),
    exemplo(
      "0199a1f0-0000-7000-8000-0000000000b2",
      "Locação",
      "Despejo, aluguel atrasado e contrato (exemplo)",
    ),
  ];
}

const mesmoTexto = (a: VersaoAgente, b: VersaoAgente) =>
  a.instrucoes === b.instrucoes && a.palavras.join("\n") === b.palavras.join("\n");

// a mesma ordem de motivos do servidor (spec 018, cenário 29)
function bloqueio(publicada: VersaoAgente, rascunho: VersaoAgente | undefined, semCanal: boolean) {
  if (rascunho === undefined) return "Não há rascunho para publicar";
  if (mesmoTexto(rascunho, publicada)) return "O rascunho é igual à versão publicada";
  if (semCanal) return "Conecte um canal antes de publicar";
  return undefined;
}

export function montarAgente(estado: EstadoDoPapel, semCanal: boolean): Agente {
  const publicada = estado.versoes.find((v) => v.status === "publicada");
  if (publicada === undefined) throw new Error("mock sem versão publicada");
  const rascunho = estado.versoes.find((v) => v.status === "rascunho");
  const motivo = bloqueio(publicada, rascunho, semCanal);
  return {
    papel: estado.papel,
    ...estado.cadastro,
    ligado: estado.ligado,
    modoAssistido: estado.modoAssistido === true,
    versaoPublicada: publicada.numero,
    publicada,
    palavrasDoNicho: estado.palavrasDoNicho,
    ...(rascunho !== undefined && { rascunho }),
    ...(motivo !== undefined && { bloqueioPublicar: motivo }),
  };
}

const proximoNumero = (estado: EstadoDoPapel) =>
  Math.max(...estado.versoes.map((v) => v.numero)) + 1;

// salvar troca o rascunho que existe ou cria o de número seguinte (spec 018, parte 2)
export function salvarRascunho(
  estado: EstadoDoPapel,
  corpo: Pick<VersaoAgente, "instrucoes" | "palavras">,
  quem: string,
) {
  const atual = estado.versoes.find((v) => v.status === "rascunho");
  if (atual !== undefined) {
    Object.assign(atual, corpo);
    return;
  }
  const criadaEm = new Date().toISOString();
  const numero = proximoNumero(estado);
  estado.versoes.unshift({
    numero,
    status: "rascunho",
    criadaEm,
    criadaPor: quem,
    vetosPorTipo: [],
    ...corpo,
  });
}

// publica o rascunho: a anterior vira superada (o servidor faz isso numa transação)
export function publicarRascunho(estado: EstadoDoPapel, quem: string) {
  const agora = new Date().toISOString();
  estado.versoes = estado.versoes.map((v): VersaoAgente => {
    if (v.status === "publicada") return { ...v, status: "superada" };
    if (v.status !== "rascunho") return v;
    return { ...v, status: "publicada", publicadaEm: agora, publicadaPor: quem };
  });
}

// reverter descarta o rascunho atual, copia a versão escolhida e publica
export function reverterPara(estado: EstadoDoPapel, origem: VersaoAgente, quem: string) {
  estado.versoes = estado.versoes.filter((v) => v.status !== "rascunho");
  salvarRascunho(estado, { instrucoes: origem.instrucoes, palavras: origem.palavras }, quem);
  publicarRascunho(estado, quem);
}
