import { useEffect, useRef, useState } from "react";

import type {
  CategoriaProducao,
  DocumentoProducao,
  ModeloProducao,
  TipoProducao,
} from "../api/tipos";
import type { OrigemDaPeca } from "../origem";
import { AtalhosRapidos } from "./atalhos-rapidos";
import { AbasDaProducao, CabecalhoDaProducao } from "./cabecalho-da-producao";
import { CartaoDoCaco } from "./cartao-do-caco";
import { categoriaDe, type Atalho } from "./categorias";
import { EditorDoDocumento } from "./editor-do-documento";
import { FaixaDaMovimentacao } from "./faixa-da-movimentacao";
import { FerramentasDaAba } from "./ferramentas-da-aba";
import { FormularioDoModelo } from "./formulario-do-modelo";
import { ProducoesRecentes } from "./producoes-recentes";
import { UsarModelo } from "./usar-modelo";
import "./producao.css";

type Janela =
  | { tipo: "novo"; tipoDoModelo: TipoProducao }
  | { tipo: "editar"; modelo: ModeloProducao }
  | { tipo: "usar"; modelo: ModeloProducao }
  | { tipo: "documento"; id: string; faltando?: number; fontes?: DocumentoProducao["fontes"] }
  | null;

interface Props {
  origem?: OrigemDaPeca;
  aoLimparOrigem?: () => void;
}

// a peça que o Caco termina com outra janela aberta espera em Produções recentes: trocar perderia
// o texto que está sendo escrito
export function TelaDeProducao({ origem = {}, aoLimparOrigem }: Props) {
  const daPeca = useOrigem(origem, aoLimparOrigem);
  const [meus, setMeus] = useState(true);
  const [janela, setJanela, fecharOuTrocar] = useJanela(origem.documento, aoLimparOrigem);
  const aba = useAba();
  const categoria = categoriaDe(aba.categoria);
  return (
    <main className="producao min-w-0 space-y-3 px-4 pt-3 pb-4">
      <CabecalhoDaProducao meus={meus} aoMudarMeus={setMeus} />
      {daPeca.valida && <FaixaDaMovimentacao origem={daPeca.valida} />}
      <AbasDaProducao ativa={aba.categoria} aoEscolher={aba.escolher} />
      <div role="tabpanel" aria-label={categoria.aba} className="space-y-3">
        <CartaoDoCaco
          key={`${categoria.valor}-${aba.atalho.vez}`}
          categoria={categoria}
          tipoInicial={aba.atalho.tipo}
          clienteInicial={daPeca.valida?.cliente}
          processoInicial={daPeca.valida?.processo}
          campoRef={aba.campo}
          aoRedigir={(doc) =>
            setJanela((atual) => atual ?? { tipo: "documento", id: doc.id, fontes: doc.fontes })
          }
        />
        <FerramentasDaAba
          key={categoria.valor}
          categoria={categoria}
          modelosAbertos={daPeca.valida !== undefined}
          aoUsar={(modelo) => setJanela({ tipo: "usar", modelo })}
          aoEditar={(modelo) => setJanela({ tipo: "editar", modelo })}
          aoNovo={(t) => setJanela({ tipo: "novo", tipoDoModelo: t })}
        />
      </div>
      <div className="grid gap-3 lg:grid-cols-[minmax(0,1fr)_336px]">
        <ProducoesRecentes meus={meus} aoAbrir={(id) => setJanela({ tipo: "documento", id })} />
        <AtalhosRapidos aoEscolher={aba.atalhar} />
      </div>
      <Janelas janela={janela} aoTrocar={fecharOuTrocar} origem={daPeca} />
    </main>
  );
}

// ?documento=<id> (link do Caco do chat) abre o editor; fechar tira o parâmetro do endereço
function useJanela(documento?: string, limpar?: () => void) {
  const [janela, setJanela] = useState<Janela>(() =>
    documento ? { tipo: "documento", id: documento } : null,
  );
  const trocar = (j: Janela) => {
    if (j === null && documento) limpar?.();
    setJanela(j);
  };
  return [janela, setJanela, trocar] as const;
}

// a aba vira a categoria; o atalho troca a aba, escolhe o tipo e leva ao pedido
function useAba() {
  const [categoria, setCategoria] = useState<CategoriaProducao>("peticao");
  const [atalho, setAtalho] = useState<{ tipo?: string; vez: number }>({ vez: 0 });
  const campo = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    if (atalho.vez === 0) return;
    campo.current?.scrollIntoView?.({ behavior: "smooth", block: "center" });
    campo.current?.focus();
  }, [atalho.vez]);
  const escolher = (c: CategoriaProducao) => {
    setCategoria(c);
    setAtalho((a) => ({ vez: a.vez }));
  };
  const atalhar = (a: Atalho) => {
    setCategoria(a.categoria);
    setAtalho((atual) => ({ tipo: a.tipo, vez: atual.vez + 1 }));
  };
  return { categoria, atalho, campo, escolher, atalhar };
}

interface JanelasProps {
  janela: Janela;
  aoTrocar: (j: Janela) => void;
  origem: ReturnType<typeof useOrigem>;
}

function Janelas({ janela, aoTrocar, origem }: JanelasProps) {
  const fechar = () => aoTrocar(null);
  switch (janela?.tipo) {
    case "novo":
      return <FormularioDoModelo tipoInicial={janela.tipoDoModelo} aoFechar={fechar} />;
    case "editar":
      return (
        <FormularioDoModelo
          tipoInicial={janela.modelo.tipo}
          modelo={janela.modelo}
          aoFechar={fechar}
        />
      );
    case "usar":
      return (
        <UsarModelo
          modelo={janela.modelo}
          aoFechar={fechar}
          clienteInicial={origem.valida?.cliente}
          processoInicial={origem.valida?.processo}
          movimentacaoId={origem.valida?.movimentacao}
          aoOrigemInvalida={origem.invalidar}
          aoCriar={(d) => {
            aoTrocar({ tipo: "documento", id: d.id, faltando: d.marcadoresFaltando });
            // o documento já guardou a movimentação; a faixa sai do endereço
            if (origem.valida) origem.limpar?.();
          }}
        />
      );
    case "documento":
      return <EditorDoDocumento {...janela} aoFechar={fechar} />;
    default:
      return null;
  }
}

// 404 da movimentação (cenário 27): a faixa some e a peça segue sem origem
function useOrigem(origem: OrigemDaPeca, limpar?: () => void) {
  const [invalida, setInvalida] = useState(false);
  const valida = origem.movimentacao !== undefined && !invalida ? origem : undefined;
  return { valida, invalidar: () => setInvalida(true), limpar };
}
