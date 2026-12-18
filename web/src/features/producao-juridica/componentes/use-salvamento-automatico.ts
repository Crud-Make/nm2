import { useEffect, useRef, useState } from "react";

import { ehStatus } from "@/api/erro";

import { useSalvarDocumento } from "../api/documentos";
import type { DocumentoProducao, StatusDocumentoProducao } from "../api/tipos";

export const ESPERA_DO_SALVAMENTO = 2000;

const HORA = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

// spec 090, item 4: salva 2 s depois da última tecla, com a versão que o servidor devolveu;
// o efeito lê o estado atual por gravar, e o relógio recomeça a cada tecla
export function useSalvamentoAutomatico(d: DocumentoProducao) {
  const salvar = useSalvarDocumento();
  const [nome, setNome] = useState(d.nome);
  const [conteudo, setConteudo] = useState(d.conteudo);
  const [status, setStatus] = useState(d.status);
  const gravado = useRef({ nome: d.nome, conteudo: d.conteudo, versao: d.versao });
  const [salvoAs, setSalvoAs] = useState<string | null>(null);
  const pendente = nome !== gravado.current.nome || conteudo !== gravado.current.conteudo;
  // depois de uma falha, só tenta de novo na próxima tecla (409 espera o recarregar)
  const [parado, setParado] = useState(false);

  const gravar = async (novoStatus: StatusDocumentoProducao = status) => {
    const corpo = { nome: nome.trim() || d.nome, conteudo, status: novoStatus };
    const doc = await salvar.mutateAsync({ id: d.id, ...corpo, versao: gravado.current.versao });
    gravado.current = { nome, conteudo, versao: doc.versao };
    setStatus(doc.status);
    setSalvoAs(HORA.format(new Date()));
  };

  useEffect(() => {
    if (!pendente || salvar.isPending || parado) return;
    const tentar = () => void gravar().catch(() => setParado(true));
    const espera = setTimeout(tentar, ESPERA_DO_SALVAMENTO);
    return () => clearTimeout(espera);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [nome, conteudo, pendente, salvar.isPending, parado]);

  const editar = (mudar: (v: string) => void) => (v: string) => {
    if (!ehStatus(salvar.error, 409)) setParado(false);
    mudar(v);
  };
  const editados = { setNome: editar(setNome), setConteudo: editar(setConteudo) };
  return { nome, conteudo, status, pendente, salvoAs, salvar, gravar, ...editados };
}

export type Salvamento = ReturnType<typeof useSalvamentoAutomatico>;
