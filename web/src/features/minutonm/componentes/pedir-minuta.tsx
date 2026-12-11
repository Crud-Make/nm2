import { useState } from "react";

import type { ItemBiblioteca } from "../api/biblioteca";
import type { Julgado } from "../api/jurisprudencia";
import type { ArtigoEscolhido } from "../api/legislacao";
import { useGerarMinuta, type Minuta } from "../api/minutas";
import { avisoSemDocumentosLigado, ConfirmarSemDocumentos } from "./confirmar-sem-documentos";
import type { CamposDoPedido } from "./campos-do-pedido";
import { OPCOES_PADRAO } from "./opcoes-da-geracao";
import { PassoContexto } from "./passo-contexto";
import { PassoGeracao } from "./passo-geracao";
import { PassoModelo } from "./passo-modelo";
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

interface Contexto {
  sigilosa: boolean;
  artigos: ArtigoEscolhido[];
  julgados: Julgado[];
  // documentos e peças prontas que o "@" pôs no contexto
  daBiblioteca: ItemBiblioteca[];
  origem?: Minuta;
  // pesquisa profunda revisada que entra no contexto (spec 066-E); "" = nenhuma
  pesquisaId: string;
}

// o Molde só troca dados do caso: não leva legislação nem pesquisa web (spec 056-C3)
function legislacaoEWeb(campos: CamposDoPedido, contexto: Contexto, molde: boolean) {
  if (molde) return {};
  const { artigos, julgados } = contexto;
  const comArtigos = {
    ...(artigos.length === 0 ? {} : { artigos }),
    ...(julgados.length === 0 ? {} : { julgados }),
  };
  const web = campos.opcoes.pesquisaWeb && campos.modo !== "chat" ? { pesquisaWeb: true } : {};
  return { ...comArtigos, ...web };
}

function corpoDoPedido(contatoId: string, campos: CamposDoPedido, contexto: Contexto) {
  const { sigilosa, daBiblioteca, origem, pesquisaId } = contexto;
  const modelo = campos.modeloId === "" ? {} : { modeloId: campos.modeloId };
  const biblioteca =
    daBiblioteca.length === 0 ? {} : { bibliotecaItemIds: daBiblioteca.map((i) => i.id) };
  const daOrigem = origem === undefined ? {} : { origemId: origem.id };
  const pesquisa = pesquisaId === "" || campos.modo === "chat" ? {} : { pesquisaId };
  const { titulo, instrucao, modo, perfilId, aderencia } = campos;
  const { esforco, tamanho, planejamento } = campos.opcoes;
  const perfil = perfilId === "" || modo === "chat" ? {} : { perfilId };
  const comAderencia = modo === "minuta" && campos.modeloId !== "" ? { aderencia } : {};
  const molde = comAderencia.aderencia === "molde";
  const opcoes = { esforco, tamanho, planejamento, ...legislacaoEWeb(campos, contexto, molde) };
  const pedido = { contatoId, titulo: titulo.trim(), instrucao, sigilosa, modo, ...opcoes };
  return {
    ...pedido,
    ...modelo,
    ...daOrigem,
    ...perfil,
    ...comAderencia,
    ...biblioteca,
    ...pesquisa,
  };
}

const camposDaOrigem = (origem?: Minuta): CamposDoPedido =>
  origem === undefined ? VAZIO : { ...VAZIO, modeloId: origem.modeloId ?? "" };

// documentos e artigos escolhidos no passo Contexto
function useContexto(inicial?: Minuta) {
  const [marcados, setMarcados] = useState<string[]>(inicial?.documentoIds ?? []);
  const [artigos, setArtigos] = useState<ArtigoEscolhido[]>([]);
  const [julgados, setJulgados] = useState<Julgado[]>([]);
  const [daBiblioteca, setDaBiblioteca] = useState<ItemBiblioteca[]>([]);
  const [sigilosa, setSigilosa] = useState(inicial?.sigilosa === true);
  const [pesquisaId, setPesquisaId] = useState("");
  const limpar = () => {
    setPesquisaId("");
    setMarcados([]);
    setArtigos([]);
    setJulgados([]);
    setDaBiblioteca([]);
    setSigilosa(false);
  };
  const biblioteca = { daBiblioteca, setDaBiblioteca };
  return {
    marcados,
    setMarcados,
    artigos,
    setArtigos,
    julgados,
    setJulgados,
    sigilosa,
    setSigilosa,
    pesquisaId,
    setPesquisaId,
    limpar,
    ...biblioteca,
  };
}

// Contexto → Modelo → Geração → Editor; a chave vale para um pedido (repetir após erro reusa)
function usePedido(contatoId: string, inicial?: Minuta) {
  const gerar = useGerarMinuta();
  const [origem, setOrigem] = useState(inicial);
  const [passo, setPasso] = useState<Passo>("contexto");
  const { limpar, ...escolhas } = useContexto(inicial);
  const { marcados, daBiblioteca } = escolhas;
  const [campos, setCampos] = useState(() => camposDaOrigem(inicial));
  const [chave, setChave] = useState(novaChave);
  const [minutaId, setMinutaId] = useState<string | null>(null);
  const [confirmando, setConfirmando] = useState(false);
  const recomecar = () => {
    setOrigem(undefined);
    setPasso("contexto");
    limpar();
    setCampos(VAZIO);
    setChave(novaChave());
    setMinutaId(null);
    gerar.reset();
  };
  const enviar = () => {
    setConfirmando(false);
    const pedido = corpoDoPedido(contatoId, campos, { ...escolhas, origem });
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
  const semDocumentos = marcados.length === 0 && daBiblioteca.length === 0;
  const pedir = () =>
    semDocumentos && avisoSemDocumentosLigado() ? setConfirmando(true) : enviar();
  const contexto = { ...escolhas, campos, setCampos };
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
          artigos={p.artigos}
          aoMudarArtigos={p.setArtigos}
          pesquisaId={p.pesquisaId}
          aoMudarPesquisa={p.setPesquisaId}
          julgados={p.julgados}
          aoMudarJulgados={p.setJulgados}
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
      comLegislacao={p.artigos.length > 0}
      contexto={{
        itens: p.daBiblioteca,
        aoMudarItens: p.setDaBiblioteca,
        artigos: p.artigos,
        aoMudarArtigos: p.setArtigos,
      }}
      aoMudar={p.setCampos}
      pedindo={p.gerar.isPending}
      erro={p.gerar.error}
      aoVoltar={() => p.setPasso("contexto")}
      aoGerar={p.pedir}
    />
  );
}
