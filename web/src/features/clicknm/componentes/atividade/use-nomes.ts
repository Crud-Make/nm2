import { useArvore, useEquipe } from "../../api/arvore";
import { useTagsDoEspaco, useTiposDeTarefa } from "../../api/cadastros";
import { useCamposDaLista } from "../../api/campos-valores";
import { useStatusDoNo } from "../../api/status";
import type { Espaco } from "../../api/tipos";
import type { Nomes } from "./historico";

function listasDe(espacos: readonly Espaco[]) {
  return espacos.flatMap((e) => [...e.listas, ...e.pastas.flatMap((p) => p.listas)]);
}

const nomeEm = (itens: readonly { id: string; nome: string }[] | undefined) => (id: string) =>
  itens?.find((i) => i.id === id)?.nome;

// o histórico grava ids; os nomes vêm do que a tela já carrega (status da lista, árvore, cadastros, equipe, campos)
export function useNomes(listaId: string): Nomes {
  const arvore = useArvore();
  const equipe = useEquipe();
  const status = useStatusDoNo("lista", listaId);
  const tipos = useTiposDeTarefa();
  const campos = useCamposDaLista(listaId);
  const listas = listasDe(arvore.data ?? []);
  const tags = useTagsDoEspaco(listas.find((l) => l.id === listaId)?.espacoId);
  return {
    pessoa: nomeEm(equipe.data),
    status: nomeEm(status.data?.itens),
    lista: nomeEm(listas),
    tipo: nomeEm(tipos.data),
    tag: nomeEm(tags.data),
    campo: (id) => campos.data?.find((c) => c.id === id),
  };
}
