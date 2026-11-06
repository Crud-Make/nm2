import { useState } from "react";

import { useGerarMinuta } from "../api/minutas";
import { avisoSemDocumentosLigado, ConfirmarSemDocumentos } from "./confirmar-sem-documentos";
import { OPCOES_PADRAO } from "./opcoes-da-geracao";
import { PassoContexto } from "./passo-contexto";
import { PassoGeracao } from "./passo-geracao";
import { PassoModelo, type CamposDoPedido } from "./passo-modelo";
import { Passos, type Passo } from "./passos";

const VAZIO: CamposDoPedido = { titulo: "", instrucao: "", modeloId: "", opcoes: OPCOES_PADRAO };
const novaChave = () => crypto.randomUUID();

interface Props {
  contatoId: string;
  aoAbrir: (minutaId: string) => void;
}

function corpoDoPedido(contatoId: string, campos: CamposDoPedido, sigilosa: boolean) {
  const modelo = campos.modeloId === "" ? {} : { modeloId: campos.modeloId };
  const { titulo, instrucao, opcoes } = campos;
  return { contatoId, titulo: titulo.trim(), instrucao, sigilosa, ...opcoes, ...modelo };
}

// Contexto → Modelo → Geração → Editor; a chave vale para um pedido (repetir após erro reusa)
function usePedido(contatoId: string) {
  const gerar = useGerarMinuta();
  const [passo, setPasso] = useState<Passo>("contexto");
  const [marcados, setMarcados] = useState<string[]>([]);
  const [campos, setCampos] = useState(VAZIO);
  const [sigilosa, setSigilosa] = useState(false);
  const [chave, setChave] = useState(novaChave);
  const [minutaId, setMinutaId] = useState<string | null>(null);
  const [confirmando, setConfirmando] = useState(false);
  const recomecar = () => {
    setPasso("contexto");
    setMarcados([]);
    setCampos(VAZIO);
    setSigilosa(false);
    setChave(novaChave());
    setMinutaId(null);
    gerar.reset();
  };
  const enviar = () => {
    setConfirmando(false);
    const pedido = corpoDoPedido(contatoId, campos, sigilosa);
    gerar.mutate(
      { ...pedido, documentoIds: marcados, chaveIdempotencia: chave },
      {
        onSuccess: (minuta) => {
          setMinutaId(minuta.id);
          setPasso("geracao");
        },
      },
    );
  };
  // sem nenhum documento, confirma antes (a menos que tenha silenciado hoje)
  const pedir = () =>
    marcados.length === 0 && avisoSemDocumentosLigado() ? setConfirmando(true) : enviar();
  const contexto = { marcados, setMarcados, campos, setCampos, sigilosa, setSigilosa };
  const confirmacao = { confirmando, setConfirmando, pedir, enviar };
  return { gerar, passo, setPasso, minutaId, recomecar, ...confirmacao, ...contexto };
}

export function PedirMinuta({ contatoId, aoAbrir }: Props) {
  const p = usePedido(contatoId);
  return (
    <section aria-labelledby="titulo-gerar" className="max-w-2xl space-y-4">
      <h2 id="titulo-gerar" className="text-base font-semibold">
        Pedir minuta
      </h2>
      <Passos atual={p.passo} />
      {p.passo === "contexto" && (
        <PassoContexto
          contatoId={contatoId}
          marcados={p.marcados}
          aoMudar={p.setMarcados}
          sigilosa={p.sigilosa}
          aoMudarSigilo={p.setSigilosa}
          aoSeguir={() => p.setPasso("modelo")}
        />
      )}
      {p.passo === "modelo" && <PassoDoModelo p={p} />}
      {p.passo === "geracao" && p.minutaId !== null && (
        <PassoGeracao minutaId={p.minutaId} aoAbrir={aoAbrir} aoPedirOutra={p.recomecar} />
      )}
    </section>
  );
}

// no passo do modelo, a confirmação de pedir sem documentos toma o lugar do formulário
function PassoDoModelo({ p }: { p: ReturnType<typeof usePedido> }) {
  if (p.confirmando) {
    return (
      <ConfirmarSemDocumentos
        aoContinuar={p.enviar}
        aoVoltar={() => {
          p.setConfirmando(false);
          p.setPasso("contexto");
        }}
      />
    );
  }
  return (
    <PassoModelo
      campos={p.campos}
      aoMudar={p.setCampos}
      pedindo={p.gerar.isPending}
      erro={p.gerar.error}
      aoVoltar={() => p.setPasso("contexto")}
      aoGerar={p.pedir}
    />
  );
}
