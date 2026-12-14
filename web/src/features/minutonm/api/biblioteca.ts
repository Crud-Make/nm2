import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { detalheDe, ErroComDetalhe, exigirComDetalhe } from "./problema";

export type PastaBiblioteca = components["schemas"]["PastaBiblioteca"];
export type ItemBiblioteca = components["schemas"]["ItemBiblioteca"];
export type TipoDoItem = ItemBiblioteca["tipo"];
export type Compartilhamento = components["schemas"]["Compartilhamento"];
type NovoItem = Omit<
  ItemBiblioteca,
  "id" | "estado" | "permissao" | "criadoEm"
>;

// pastas que o advogado vê: as suas e as compartilhadas com ele (spec 056, item 21)
export function usePastas() {
  return useQuery({
    queryKey: chaves.pastas,
    queryFn: async () =>
      exigirComDetalhe(
        await cliente.GET("/v1/biblioteca/pastas"),
        "listar pastas",
      ).itens,
  });
}

// itens da pasta; relê enquanto algum documento estiver extraindo
export function useItensDaPasta(pastaId: string) {
  return useQuery({
    queryKey: chaves.itensDaPasta(pastaId),
    queryFn: async () =>
      exigirComDetalhe(
        await cliente.GET("/v1/biblioteca/itens", {
          params: { query: { pastaId } },
        }),
        "listar itens",
      ).itens,
    refetchInterval: (consulta) =>
      consulta.state.data?.some((i) => i.estado === "extraindo") === true
        ? 4000
        : false,
  });
}

// o "@" da caixa: busca por nome e tipo, só enquanto o menu está aberto
export function useBuscarNaBiblioteca(
  busca: string,
  tipo: TipoDoItem | "",
  ligada: boolean,
) {
  const q = busca.trim();
  return useQuery({
    queryKey: chaves.buscaNaBiblioteca(q, tipo),
    enabled: ligada,
    queryFn: async () => {
      const query = {
        ...(q === "" ? {} : { q }),
        ...(tipo === "" ? {} : { tipo }),
      };
      return exigirComDetalhe(
        await cliente.GET("/v1/biblioteca/itens", { params: { query } }),
        "buscar na biblioteca",
      ).itens;
    },
  });
}

function useInvalidarBiblioteca() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.biblioteca });
}

export function useCriarPasta() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (p: { nome: string; paiId?: string; chave: string }) => {
      const pai = p.paiId === undefined ? {} : { paiId: p.paiId };
      const body = { nome: p.nome, ...pai, chaveIdempotencia: p.chave };
      return exigirComDetalhe(
        await cliente.POST("/v1/biblioteca/pastas", { body }),
        "criar pasta",
      );
    },
    onSettled: invalidar,
  });
}

// só a pasta vazia se apaga (409 com itens ou subpastas)
export function useApagarPasta() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (id: string) => {
      const params = { path: { id } };
      const { error, response } = await cliente.DELETE(
        "/v1/biblioteca/pastas/{id}",
        { params },
      );
      if (!response.ok)
        throw new ErroComDetalhe(
          response.status,
          detalheDe(error),
          "apagar pasta",
        );
    },
    onSettled: invalidar,
  });
}

export function useApagarItem() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (id: string) => {
      const params = { path: { id } };
      const { error, response } = await cliente.DELETE(
        "/v1/biblioteca/itens/{id}",
        { params },
      );
      if (!response.ok)
        throw new ErroComDetalhe(
          response.status,
          detalheDe(error),
          "apagar item",
        );
    },
    onSettled: invalidar,
  });
}

// modelo, prompt ou artigo da legislação: o item só referencia
export function useCriarItem() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (p: { item: NovoItem; chave: string }) => {
      const body = { ...p.item, chaveIdempotencia: p.chave };
      return exigirComDetalhe(
        await cliente.POST("/v1/biblioteca/itens", { body }),
        "criar item",
      );
    },
    onSettled: invalidar,
  });
}

// documento ou peça pronta: sobe o arquivo (texto extraído em segundo plano) e põe na pasta
export function useEnviarDocumento() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (p: {
      pastaId: string;
      tipo: "documento" | "peca";
      arquivo: File;
    }) => {
      const enviado = exigirComDetalhe(
        await cliente.POST("/v1/biblioteca/documentos", {
          body: { arquivo: p.arquivo },
          bodySerializer: (corpo) => comArquivo(corpo.arquivo),
        }),
        "enviar documento",
      );
      const nome = p.arquivo.name.slice(0, 160);
      const chaveIdempotencia = crypto.randomUUID();
      const body = {
        pastaId: p.pastaId,
        tipo: p.tipo,
        nome,
        arquivoId: enviado.id,
        chaveIdempotencia,
      };
      return exigirComDetalhe(
        await cliente.POST("/v1/biblioteca/itens", { body }),
        "criar item",
      );
    },
    onSettled: invalidar,
  });
}

function comArquivo(arquivo: string | Blob): FormData {
  const dados = new FormData();
  dados.append("arquivo", arquivo);
  return dados;
}

// troca com quem a pasta ou o item é compartilhado (lista vazia = só o dono)
export function useCompartilhar() {
  const invalidar = useInvalidarBiblioteca();
  return useMutation({
    mutationFn: async (p: {
      alvo: "pasta" | "item";
      id: string;
      lista: Compartilhamento[];
    }) => {
      const params = { path: { id: p.id } };
      const body = { compartilhamentos: p.lista };
      const resposta =
        p.alvo === "pasta"
          ? await cliente.PUT("/v1/biblioteca/pastas/{id}/compartilhamentos", {
              params,
              body,
            })
          : await cliente.PUT("/v1/biblioteca/itens/{id}/compartilhamentos", {
              params,
              body,
            });
      return exigirComDetalhe(resposta, "compartilhar").compartilhamentos;
    },
    onSettled: invalidar,
  });
}

// com quem está compartilhado hoje, para a tela partir disso (o PUT troca a lista inteira)
export function useCompartilhamentos(alvo: "pasta" | "item", id: string) {
  return useQuery({
    queryKey: chaves.compartilhamentos(alvo, id),
    queryFn: async () => {
      const params = { path: { id } };
      const resposta =
        alvo === "pasta"
          ? await cliente.GET("/v1/biblioteca/pastas/{id}/compartilhamentos", {
              params,
            })
          : await cliente.GET("/v1/biblioteca/itens/{id}/compartilhamentos", {
              params,
            });
      return exigirComDetalhe(resposta, "ler compartilhamento")
        .compartilhamentos;
    },
  });
}

// as pessoas do escritório, para compartilhar com alguém
export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () =>
      exigirComDetalhe(await cliente.GET("/v1/usuarios"), "listar equipe")
        .itens,
  });
}
