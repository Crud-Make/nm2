import {
  useMutation,
  useMutationState,
  useQueryClient,
  type InfiniteData,
  type Mutation,
  type QueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ehStatus, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";
import type { Mensagem } from "@/api/tipos";

import { chaves } from "./chaves";

interface Base {
  conversaId: string;
  // uma por envio; o reenvio repete a mesma para a Meta não receber duas vezes (spec 005, cenário 12)
  chave: string;
  autorNome: string;
  // só depois de a pessoa confirmar "Enviar mesmo assim" (spec 008, cenário 6)
  confirmarBloqueado?: boolean;
}

export type Envio =
  | (Base & { tipo: "texto"; texto: string })
  | (Base & { tipo: "midia"; arquivo: File; legenda?: string; voz: boolean })
  // texto é a prévia já preenchida: serve só para o balão otimista (spec 009, comportamento 7)
  | (Base & {
      tipo: "template";
      templateId: string;
      variaveis: Record<string, string>;
      texto: string;
    });

type Pagina =
  paths["/v1/conversas/{id}/mensagens"]["get"]["responses"][200]["content"]["application/json"];
type MutacaoDeEnvio = Mutation<Mensagem, Error, Envio, unknown>;

const chaveDoEnvio = (conversaId: string) => ["envio", conversaId] as const;

type EnvioDeTemplate = Extract<Envio, { tipo: "template" }>;

async function enviarTemplate(
  envio: EnvioDeTemplate,
  params: { path: { id: string } },
) {
  const body = {
    templateId: envio.templateId,
    variaveis: envio.variaveis,
    chaveIdempotencia: envio.chave,
    confirmarBloqueado: envio.confirmarBloqueado,
  };
  return exigir(
    await cliente.POST("/v1/conversas/{id}/mensagens/template", {
      params,
      body,
    }),
    "enviar template",
  );
}

async function enviar(envio: Envio): Promise<Mensagem> {
  const params = { path: { id: envio.conversaId } };
  if (envio.tipo === "texto") {
    const body = {
      texto: envio.texto,
      chaveIdempotencia: envio.chave,
      confirmarBloqueado: envio.confirmarBloqueado,
    };
    return exigir(
      await cliente.POST("/v1/conversas/{id}/mensagens", { params, body }),
      "enviar texto",
    );
  }
  if (envio.tipo === "template") return enviarTemplate(envio, params);
  const { arquivo, chave, legenda, voz, confirmarBloqueado } = envio;
  const resultado = await cliente.POST("/v1/conversas/{id}/mensagens/midia", {
    params,
    body: {
      arquivo,
      chaveIdempotencia: chave,
      legenda,
      voz,
      confirmarBloqueado,
    },
    bodySerializer: (corpo) => {
      const dados = new FormData();
      dados.append("arquivo", corpo.arquivo);
      dados.append("chaveIdempotencia", corpo.chaveIdempotencia);
      if (corpo.legenda !== undefined && corpo.legenda !== "")
        dados.append("legenda", corpo.legenda);
      dados.append("voz", String(corpo.voz ?? false));
      if (corpo.confirmarBloqueado === true)
        dados.append("confirmarBloqueado", "true");
      return dados;
    },
  });
  return exigir(resultado, "enviar arquivo");
}

// a resposta substitui a otimista; repetir a chave devolve a mesma mensagem, então troca no lugar
function gravarNoHistorico(
  queryClient: QueryClient,
  conversaId: string,
  mensagem: Mensagem,
) {
  queryClient.setQueryData<InfiniteData<Pagina, string>>(
    chaves.mensagens(conversaId),
    (atual) => {
      if (atual === undefined) return atual;
      const existe = atual.pages.some((pagina) =>
        pagina.itens.some((m) => m.id === mensagem.id),
      );
      const pages = atual.pages.map((pagina, indice) => {
        if (existe)
          return {
            ...pagina,
            itens: pagina.itens.map((m) =>
              m.id === mensagem.id ? mensagem : m,
            ),
          };
        return indice === 0
          ? { ...pagina, itens: [mensagem, ...pagina.itens] }
          : pagina;
      });
      return { ...atual, pages };
    },
  );
}

function descartar(queryClient: QueryClient, envio: Envio) {
  const cache = queryClient.getMutationCache();
  cache
    .findAll({ predicate: (m) => m.state.variables === envio })
    .forEach((m) => cache.remove(m));
}

// envios da mesma conversa saem em fila, na ordem em que foram feitos; falhou, fica até tentar de novo
export function useEnviar(conversaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: chaveDoEnvio(conversaId),
    mutationFn: enviar,
    scope: { id: `envio-${conversaId}` },
    gcTime: Infinity,
    onSuccess: (mensagem, envio) => {
      gravarNoHistorico(queryClient, conversaId, mensagem);
      if (mensagem.status !== "falhou") descartar(queryClient, envio);
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
    },
    onError: (erro) => {
      // 409: perdeu a conversa ou a janela fechou; reler troca a caixa pelo aviso certo
      if (ehStatus(erro, 409))
        void queryClient.invalidateQueries({
          queryKey: chaves.conversa(conversaId),
        });
    },
  }).mutate;
}

export interface EnvioNaTela {
  envio: Envio;
  status: MutacaoDeEnvio["state"]["status"];
  submittedAt: number;
  erro: Error | null;
  resposta: Mensagem | undefined;
}

export function useEnviosDaConversa(conversaId: string): EnvioNaTela[] {
  return useMutationState<EnvioNaTela | undefined, MutacaoDeEnvio>({
    filters: { mutationKey: chaveDoEnvio(conversaId) },
    select: ({ state }) =>
      state.variables === undefined
        ? undefined
        : {
            envio: state.variables,
            status: state.status,
            submittedAt: state.submittedAt,
            erro: state.error,
            resposta: state.data,
          },
  }).filter((item) => item !== undefined);
}

export function useDescartarEnvio() {
  const queryClient = useQueryClient();
  return (envio: Envio) => descartar(queryClient, envio);
}
