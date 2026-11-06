import { useState } from "react";

import { useGerarMinuta, type Minuta } from "../api/minutas";
import { avisoSemDocumentosLigado, ConfirmarSemDocumentos } from "./confirmar-sem-documentos";
import { OPCOES_PADRAO } from "./opcoes-da-geracao";
import { PassoContexto } from "./passo-contexto";
import { PassoGeracao } from "./passo-geracao";
import { PassoModelo, type CamposDoPedido } from "./passo-modelo";
import { Passos, type Passo } from "./passos";

const VAZIO: CamposDoPedido = {
  titulo: "",
  instrucao: "",
  modeloId: "",
  modo: "minuta",
  perfilId: "",
  aderencia: "rigoroso",
  opcoes: OPCOES_PADRAO,
};
const novaChave = () => crypto.randomUUID();

interface Props {
  contatoId: string;
  aoAbrir: (minutaId: string) => void;
  // "Gerar minuta com esta conversa/análise": a caixa abre com os documentos e o modelo dela
  origem?: Minuta;
}

function corpoDoPedido(
  contatoId: string,
  campos: CamposDoPedido,
  sigilosa: boolean,
  origem?: Minuta,
) {
  const modelo = campos.modeloId === "" ? {} : { modeloId: campos.modeloId };
  const daOrigem = origem === undefined ? {} : { origemId: origem.id };
  const { titulo, instrucao, modo, perfilId, aderencia, opcoes } = campos;
  const perfil = perfilId === "" || modo === "chat" ? {} : { perfilId };
  const comAderencia = modo === "minuta" && campos.modeloId !== "" ? { aderencia } : {};
  const pedido = { contatoId, titulo: titulo.trim(), instrucao, sigilosa, modo, ...opcoes };
  return { ...pedido, ...modelo, ...daOrigem, ...perfil, ...comAderencia };
}

const camposDaOrigem = (origem?: Minuta): CamposDoPedido =>
  origem === undefined ? VAZIO : { ...VAZIO, modeloId: origem.modeloId ?? "" };

// Contexto → Modelo → Geração → Editor; a chave vale para um pedido (repetir após erro reusa)
function usePedido(contatoId: string, inicial?: Minuta) {
  const gerar = useGerarMinuta();
  const [origem, setOrigem] = useState(inicial);
  const [passo, setPasso] = useState<Passo>("contexto");
  const [marcados, setMarcados] = useState<string[]>(inicial?.documentoIds ?? []);
  const [campos, setCampos] = useState(() => camposDaOrigem(inicial));
  const [sigilosa, setSigilosa] = useState(inicial?.sigilosa === true);
  const [chave, setChave] = useState(novaChave);
  const [minutaId, setMinutaId] = useState<string | null>(null);
  const [confirmando, setConfirmando] = useState(false);
  const recomecar = () => {
    setOrigem(undefined);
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
    const pedido = corpoDoPedido(contatoId, campos, sigilosa, origem);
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
  return { gerar, origem, passo, setPasso, minutaId, recomecar, ...confirmacao, ...contexto };
}

export function PedirMinuta({ contatoId, aoAbrir, origem }: Props) {
  const p = usePedido(contatoId, origem);
  return (
    <section aria-labelledby="titulo-gerar" className="max-w-2xl space-y-4">
      <h2 id="titulo-gerar" className="text-base font-semibold">
        Pedir minuta
      </h2>
      <Passos atual={p.passo} modo={p.campos.modo} />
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
      origem={p.origem}
      campos={p.campos}
      aoMudar={p.setCampos}
      pedindo={p.gerar.isPending}
      erro={p.gerar.error}
      aoVoltar={() => p.setPasso("contexto")}
      aoGerar={p.pedir}
    />
  );
}
