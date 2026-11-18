import { useRef, useState } from "react";

import { ehStatus } from "@/api/erro";

import {
  useCriarResposta,
  useEditarResposta,
  type NovaResposta,
  type RespostaRapida,
} from "../api/respostas";
import { mudancas, novaResposta, validar, type Campos } from "../campos";

export function mensagemDoErro(erro: Error): string {
  if (ehStatus(erro, 409)) return "Esse atalho já existe";
  if (ehStatus(erro, 403)) return "Só gestor ou admin mexe nas respostas do escritório.";
  if (ehStatus(erro, 404)) return "Essa resposta não existe mais. Feche e veja a lista de novo.";
  return "Não foi possível salvar. Revise os campos e tente de novo.";
}

// tentar de novo com o mesmo corpo reusa a chave e não duplica; corpo novo, chave nova (regra 13)
function useChaveDoCorpo() {
  const ultima = useRef<{ corpo: string; chave: string } | null>(null);
  return (nova: NovaResposta) => {
    const corpo = JSON.stringify(nova);
    if (ultima.current?.corpo !== corpo) ultima.current = { corpo, chave: crypto.randomUUID() };
    return ultima.current.chave;
  };
}

export function useSalvar(resposta: RespostaRapida | undefined, aoFechar: () => void) {
  const [aviso, setAviso] = useState<string>();
  const chaveDe = useChaveDoCorpo();
  const criar = useCriarResposta();
  const editar = useEditarResposta(resposta?.id ?? "");
  const mutacao = resposta === undefined ? criar : editar;

  function salvar(campos: Campos, compartilhada: boolean) {
    const lido = validar(campos);
    if (!lido.ok) return setAviso(lido.erro);
    setAviso(undefined);
    if (resposta === undefined) {
      const nova = novaResposta(lido.campos, compartilhada);
      criar.mutate({ nova, chave: chaveDe(nova) }, { onSuccess: aoFechar });
      return;
    }
    if (resposta.atalho !== undefined && lido.campos.atalho === "") {
      return setAviso("O atalho não pode ficar em branco depois de criado.");
    }
    const edicao = mudancas(resposta, lido.campos);
    if (Object.keys(edicao).length === 0) return setAviso("Nada mudou nesta resposta.");
    editar.mutate(edicao, { onSuccess: aoFechar });
  }

  const erro = aviso ?? (mutacao.error === null ? undefined : mensagemDoErro(mutacao.error));
  return { salvar, erro, pendente: mutacao.isPending };
}
