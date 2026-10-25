import type { Editor } from "@tiptap/react";
import { useState } from "react";

import { ehStatus } from "@/api/erro";

import { useMinuta, useSalvarConteudo, type Minuta } from "../api/minuta";

// guarda a versão em que o texto local se baseia; o 409 mantém o texto e só troca a base ao recarregar
export function useSalvar(minuta: Minuta, editor: Editor) {
  const [versaoBase, setVersaoBase] = useState(minuta.versaoAtual);
  const [salvoEm, setSalvoEm] = useState<Date | null>(null);
  const [conflito, setConflito] = useState(false);
  const salvar = useSalvarConteudo(minuta.id);
  const leitura = useMinuta(minuta.id);

  function enviar(aoSalvar: () => void) {
    salvar.mutate(
      { conteudo: editor.getJSON(), versaoBase },
      {
        onSuccess: (nova) => {
          setVersaoBase(nova.versaoAtual);
          setSalvoEm(new Date());
          aoSalvar();
        },
        onError: (erro) => setConflito(ehStatus(erro, 409)),
      },
    );
  }

  async function recarregarBase() {
    const { data } = await leitura.refetch();
    if (data === undefined) return;
    setVersaoBase(data.versaoAtual);
    setConflito(false);
    salvar.reset();
  }

  return {
    enviar,
    recarregarBase,
    salvando: salvar.isPending,
    erro: salvar.isError && !conflito,
    conflito,
    recarregando: leitura.isFetching,
    salvoEm,
  };
}
