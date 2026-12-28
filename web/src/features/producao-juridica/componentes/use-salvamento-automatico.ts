import { useEffect, useRef, useState } from "react";

import { ehStatus } from "@/api/erro";

import { useSalvarDocumento } from "../api/documentos";
import type { DocumentoProducao, StatusDocumentoProducao } from "../api/tipos";

export const ESPERA_DO_SALVAMENTO = 2000;

interface Ajuste {
  conteudo: string;
  versao: number;
}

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

  // o ajuste do Caco (spec 093, item 17) grava o texto proposto com a versão que ele ajustou
  const gravar = async (novoStatus: StatusDocumentoProducao = status, ajuste?: Ajuste) => {
    const texto = ajuste?.conteudo ?? conteudo;
    const corpo = { nome: nome.trim() || d.nome, conteudo: texto, status: novoStatus };
    const versao = ajuste?.versao ?? gravado.current.versao;
    const doc = await salvar.mutateAsync({ id: d.id, ...corpo, versao });
    gravado.current = { nome, conteudo: texto, versao: doc.versao };
    if (ajuste) setConteudo(texto);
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

// Esc e o clique fora: espera o salvamento em curso, grava o que falta e só então fecha;
// não gravou, a janela fica aberta com o texto
export function useFecharSalvando(e: Salvamento, aoFechar: () => void) {
  const [saindo, setSaindo] = useState(false);
  const [barrada, setBarrada] = useState(false);
  const salvando = e.salvar.isPending;
  useEffect(() => {
    if (!saindo || salvando) return;
    if (!e.pendente) {
      aoFechar();
      return;
    }
    void e.gravar().catch(() => {
      setSaindo(false);
      setBarrada(true);
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [saindo, salvando, e.pendente]);
  return { fechar: () => setSaindo(true), barrada };
}
