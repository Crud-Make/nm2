import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import type { ModeloProducao, TipoProducao } from "../api/tipos";
import { AbaIndisponivel } from "./aba-indisponivel";
import { EditorDoDocumento } from "./editor-do-documento";
import { FormularioDoModelo } from "./formulario-do-modelo";
import { GaleriaDeModelos } from "./galeria-de-modelos";
import { UsarModelo } from "./usar-modelo";

const ABAS = [
  { valor: "peticoes", rotulo: "Petições" },
  { valor: "documentos", rotulo: "Documentos" },
  { valor: "fundamentacao", rotulo: "Fundamentação" },
  { valor: "ia", rotulo: "IA Jurídica" },
] as const;

type Aba = (typeof ABAS)[number]["valor"];

type Janela =
  | { tipo: "novo"; tipoDoModelo: TipoProducao }
  | { tipo: "editar"; modelo: ModeloProducao }
  | { tipo: "usar"; modelo: ModeloProducao }
  | { tipo: "documento"; id: string; faltando?: number }
  | null;

export function TelaDeProducao() {
  const [aba, setAba] = useState<Aba>("peticoes");
  const [busca, setBusca] = useState("");
  const [janela, setJanela] = useState<Janela>(null);
  const galeria = (tipo: TipoProducao) => (
    <GaleriaDeModelos
      tipo={tipo}
      busca={busca}
      aoUsar={(modelo) => setJanela({ tipo: "usar", modelo })}
      aoEditar={(modelo) => setJanela({ tipo: "editar", modelo })}
      aoAbrirDocumento={(id) => setJanela({ tipo: "documento", id })}
    />
  );
  return (
    <main className="min-w-0 space-y-6 p-4 md:px-10 md:py-8">
      <Cabecalho
        busca={busca}
        aoBuscar={setBusca}
        aoNovo={(t) => setJanela({ tipo: "novo", tipoDoModelo: t })}
      />
      <div>
        <Abas ativa={aba} aoEscolher={setAba} />
        <div role="tabpanel" className="pt-4">
          {aba === "peticoes" && galeria("peticao")}
          {aba === "documentos" && galeria("documento")}
          {aba === "fundamentacao" && <AbaIndisponivel titulo="Fundamentação" />}
          {aba === "ia" && <AbaIndisponivel titulo="IA Jurídica" />}
        </div>
      </div>
      <Janelas janela={janela} aoTrocar={setJanela} />
    </main>
  );
}

function Abas({ ativa, aoEscolher }: { ativa: Aba; aoEscolher: (a: Aba) => void }) {
  return (
    <div role="tablist" className="flex gap-1 overflow-x-auto border-b">
      {ABAS.map((a) => (
        <button
          key={a.valor}
          type="button"
          role="tab"
          aria-selected={ativa === a.valor}
          onClick={() => aoEscolher(a.valor)}
          className={`-mb-px shrink-0 border-b-2 px-3 py-2 text-xs ${ativa === a.valor ? "border-canal-acento font-medium text-foreground" : "border-transparent text-muted-foreground hover:text-foreground"}`}
        >
          {a.rotulo}
        </button>
      ))}
    </div>
  );
}

function Janelas({ janela, aoTrocar }: { janela: Janela; aoTrocar: (j: Janela) => void }) {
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
          aoCriar={(d) => aoTrocar({ tipo: "documento", id: d.id, faltando: d.marcadoresFaltando })}
        />
      );
    case "documento":
      return <EditorDoDocumento id={janela.id} faltando={janela.faltando} aoFechar={fechar} />;
    default:
      return null;
  }
}

interface CabecalhoProps {
  busca: string;
  aoBuscar: (b: string) => void;
  aoNovo: (tipo: TipoProducao) => void;
}

function Cabecalho({ busca, aoBuscar, aoNovo }: CabecalhoProps) {
  const [menu, setMenu] = useState(false);
  const escolher = (tipo: TipoProducao) => {
    setMenu(false);
    aoNovo(tipo);
  };
  return (
    <header className="flex flex-wrap items-end justify-between gap-3">
      <div className="space-y-3">
        <div>
          <h1 className="text-lg font-semibold">Produção Jurídica</h1>
          <p className="text-sm text-muted-foreground">
            Laboratório jurídico do escritório — modelos e documentos
          </p>
        </div>
        <Input
          type="search"
          aria-label="Buscar modelos"
          placeholder="Buscar em tudo..."
          value={busca}
          onChange={(e) => aoBuscar(e.target.value)}
          className="h-9 sm:w-72"
        />
      </div>
      <div className="relative">
        <Button aria-expanded={menu} onClick={() => setMenu((v) => !v)}>
          Novo Documento
        </Button>
        {menu && (
          <div className="absolute right-0 z-10 mt-1 w-64 rounded-lg border bg-card p-1 shadow-flutuante">
            <ItemDoMenu rotulo="Novo modelo de petição" aoClicar={() => escolher("peticao")} />
            <ItemDoMenu rotulo="Novo modelo de documento" aoClicar={() => escolher("documento")} />
          </div>
        )}
      </div>
    </header>
  );
}

function ItemDoMenu({ rotulo, aoClicar }: { rotulo: string; aoClicar: () => void }) {
  return (
    <button
      type="button"
      onClick={aoClicar}
      className="w-full rounded px-2 py-1.5 text-left text-sm hover:bg-pairar"
    >
      {rotulo}
    </button>
  );
}
