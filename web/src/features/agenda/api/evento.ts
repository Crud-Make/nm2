import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, operations } from "@/api/esquema";

import { chaves } from "./chaves";

export type Tarefa = components["schemas"]["Tarefa"];
export type TipoEvento = components["schemas"]["TipoEvento"];
export type NovoEvento = operations["criarTarefa"]["requestBody"]["content"]["application/json"];
export type EdicaoDeEvento =
  operations["editarTarefa"]["requestBody"]["content"]["application/json"];

// o prefixo "agenda" cobre as chaves de eventos e números da grade
function useInvalidarAgenda() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.agenda });
}

// a chave nasce com o formulário aberto: clique duplo repete a mesma e o servidor cria um só
export function useCriarEvento(chave: string) {
  const invalidar = useInvalidarAgenda();
  return useMutation({
    mutationFn: async (corpo: NovoEvento) =>
      exigir(
        await cliente.POST("/v1/tarefas", {
          params: { header: { "Idempotency-Key": chave } },
          body: corpo,
        }),
        "criar evento",
      ),
    onSuccess: invalidar,
  });
}

export function useEditarEvento(id: string) {
  const invalidar = useInvalidarAgenda();
  return useMutation({
    mutationFn: async (corpo: EdicaoDeEvento) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", { params: { path: { id } }, body: corpo }),
        "editar evento",
      ),
    onSuccess: invalidar,
  });
}

export function useApagarEvento(id: string) {
  const invalidar = useInvalidarAgenda();
  return useMutation({
    mutationFn: async () => {
      const resultado = await cliente.DELETE("/v1/tarefas/{id}", { params: { path: { id } } });
      if (!resultado.response.ok) exigir(resultado, "apagar evento");
    },
    onSuccess: invalidar,
  });
}

export function useHorariosLivres(aberto: boolean) {
  return useQuery({
    queryKey: [...chaves.agenda, "horarios-livres"],
    enabled: aberto,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/agenda/horarios-livres"), "ler horários livres").itens,
  });
}

export function useColaboradores() {
  return useQuery({
    queryKey: ["usuarios"],
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

export function useContatos(busca: string) {
  return useQuery({
    queryKey: ["contatos", "busca", busca],
    enabled: busca.trim().length >= 2,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", { params: { query: { busca, limite: 8 } } }),
        "buscar contatos",
      ).itens,
  });
}

// shortcut: lê até 3 páginas do período; agenda com mais eventos que isso sai cortada no PDF
export async function eventosDoPeriodo(de: Date, ate: Date, responsavel?: string) {
  const itens: Tarefa[] = [];
  for (let pagina = 1; pagina <= 3; pagina++) {
    const query = { de: de.toISOString(), ate: ate.toISOString(), responsavel, pagina };
    const lido = exigir(await cliente.GET("/v1/tarefas", { params: { query } }), "ler agenda");
    itens.push(...lido.itens);
    if (itens.length >= lido.total) break;
  }
  return itens.filter((t) => t.inicio !== undefined);
}
