import type { Editor } from "@tiptap/react";
import { useEffect, useState } from "react";

import { ehStatus } from "@/api/erro";

import { useMinuta, useSalvarConteudo, type Minuta } from "../api/minuta";

// texto mexido desde a última versão gravada; trocar o conteúdo sem `emitUpdate` não conta
function useSujo(editor: Editor) {
  const [sujo, setSujo] = useState(false);
  useEffect(() => {
    const marcar = () => setSujo(true);
    editor.on("update", marcar);
    return () => {
      editor.off("update", marcar);
    };
  }, [editor]);
  return [sujo, setSujo] as const;
}

// grava o texto da tela sobre a versão base; o 409 vira conflito, sem perder o texto
function useEnvio(
  minutaId: string,
  editor: Editor,
  aoSalvar: (versao: number, mudouDepois: boolean) => void,
) {
  const [salvoEm, setSalvoEm] = useState<Date | null>(null);
  const [conflito, setConflito] = useState(false);
  const salvar = useSalvarConteudo(minutaId);
  const enviar = (versaoBase: number) => {
    const enviado = editor.state.doc;
    salvar.mutate(
      { conteudo: editor.getJSON(), versaoBase },
      {
        onSuccess: (nova) => {
          setSalvoEm(new Date());
          aoSalvar(nova.versaoAtual, !editor.state.doc.eq(enviado));
        },
        onError: (erro) => setConflito(ehStatus(erro, 409)),
      },
    );
  };
  const limpar = () => {
    setConflito(false);
    salvar.reset();
  };
  return {
    enviar,
    limpar,
    salvoEm,
    conflito,
    salvando: salvar.isPending,
    erro: salvar.isError,
  };
}

// guarda a versão em que o texto local se baseia; o 409 mantém o texto e só troca a base ao recarregar
export function useSalvar(minuta: Minuta, editor: Editor) {
  const [versaoBase, setVersaoBase] = useState(minuta.versaoAtual);
  const [sujo, setSujo] = useSujo(editor);
  // o que foi escrito enquanto salvava ainda não está na versão nova
  const envio = useEnvio(minuta.id, editor, (versao, mudouDepois) => {
    setVersaoBase(versao);
    setSujo(mudouDepois);
  });
  const leitura = useMinuta(minuta.id);

  // com `trocarTexto`, a versão nova do servidor (alteração aceita, citações conferidas) vai para a tela;
  // sem, o texto local fica e só a base muda (409 ao salvar)
  async function rebasear(trocarTexto: boolean) {
    const { data, isSuccess } = await leitura.refetch();
    // na falha, `data` é a versão velha do cache
    if (!isSuccess) return;
    if (trocarTexto) {
      editor.commands.setContent(data.conteudo ?? "", { emitUpdate: false });
      setSujo(false);
    }
    setVersaoBase(data.versaoAtual);
    envio.limpar();
  }

  return {
    enviar: () => envio.enviar(versaoBase),
    recarregarBase: () => rebasear(false),
    trazerDoServidor: () => rebasear(true),
    versaoBase,
    sujo,
    salvando: envio.salvando,
    erro: envio.erro && !envio.conflito,
    conflito: envio.conflito,
    recarregando: leitura.isFetching,
    salvoEm: envio.salvoEm,
  };
}

export type Salvamento = ReturnType<typeof useSalvar>;
