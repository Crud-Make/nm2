import { useState } from "react";

import { useGerarMinuta } from "../api/minutas";
import { PassoContexto } from "./passo-contexto";
import { PassoGeracao } from "./passo-geracao";
import { PassoModelo, type CamposDoPedido } from "./passo-modelo";
import { Passos, type Passo } from "./passos";

const VAZIO: CamposDoPedido = { titulo: "", instrucao: "", modeloId: "" };
const novaChave = () => crypto.randomUUID();

interface Props {
  contatoId: string;
  aoAbrir: (minutaId: string) => void;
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
    const modelo = campos.modeloId === "" ? {} : { modeloId: campos.modeloId };
    const pedido = {
      contatoId,
      titulo: campos.titulo.trim(),
      instrucao: campos.instrucao,
      sigilosa,
    };
    gerar.mutate(
      { ...pedido, ...modelo, documentoIds: marcados, chaveIdempotencia: chave },
      {
        onSuccess: (minuta) => {
          setMinutaId(minuta.id);
          setPasso("geracao");
        },
      },
    );
  };
  const contexto = { marcados, setMarcados, campos, setCampos, sigilosa, setSigilosa };
  return { gerar, passo, setPasso, minutaId, recomecar, enviar, ...contexto };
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
      {p.passo === "modelo" && (
        <PassoModelo
          campos={p.campos}
          aoMudar={p.setCampos}
          pedindo={p.gerar.isPending}
          erro={p.gerar.error}
          aoVoltar={() => p.setPasso("contexto")}
          aoGerar={p.enviar}
        />
      )}
      {p.passo === "geracao" && p.minutaId !== null && (
        <PassoGeracao minutaId={p.minutaId} aoAbrir={aoAbrir} aoPedirOutra={p.recomecar} />
      )}
    </section>
  );
}
