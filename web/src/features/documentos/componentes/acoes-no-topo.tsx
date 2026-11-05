import { useState } from "react";

import type { OrigemDoDocumento } from "../api/guardar";
import { ConversorDocumentos } from "./conversor/conversor-documentos";
import { EscanerDocumento } from "./escaner/escaner-documento";
import { GuardarNaPasta } from "./guardar-na-pasta";

interface Props {
  aoAbrirPasta: (pastaId: string) => void;
}

const BOTAO =
  "grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

// ScanLine e ArrowLeftRight do lucide, como no NM ONE (AcoesDeDocumentoNoTopo.tsx)
const ESCANEAR = [
  "M3 7V5a2 2 0 0 1 2-2h2",
  "M17 3h2a2 2 0 0 1 2 2v2",
  "M21 17v2a2 2 0 0 1-2 2h-2",
  "M7 21H5a2 2 0 0 1-2-2v-2",
  "M7 12h10",
];
const CONVERTER = ["M8 3 4 7l4 4", "M4 7h16", "m16 21 4-4-4-4", "M20 17H4"];

// Escanear e Converter no topo (NM ONE AppLayout.tsx:43); abrem em janela, com "Guardar na pasta" no fim.
export function AcoesDeDocumentoNoTopo({ aoAbrirPasta }: Props) {
  const [aberto, setAberto] = useState<"escaner" | "conversor" | null>(null);
  const fechar = () => setAberto(null);
  const guardar = (pdf: { blob: Blob; nome: string }, origem: OrigemDoDocumento) => (
    <GuardarNaPasta
      key={pdf.nome}
      arquivo={pdf.blob}
      nomeSugerido={pdf.nome}
      origem={origem}
      aoAbrirPasta={(id) => {
        fechar();
        aoAbrirPasta(id);
      }}
    />
  );

  return (
    <>
      <Gatilho
        rotulo="Escanear documento"
        tracos={ESCANEAR}
        aoClicar={() => setAberto("escaner")}
      />
      <Gatilho
        rotulo="Converter documento"
        tracos={CONVERTER}
        aoClicar={() => setAberto("conversor")}
      />
      {aberto === "escaner" && <EscanerDocumento aoFechar={fechar} guardar={guardar} />}
      {aberto === "conversor" && (
        <ConversorDocumentos aoFechar={fechar} guardar={(r) => guardar(r, "upload")} />
      )}
    </>
  );
}

function Gatilho(props: { rotulo: string; tracos: string[]; aoClicar: () => void }) {
  return (
    <button
      type="button"
      aria-label={props.rotulo}
      title={props.rotulo}
      onClick={props.aoClicar}
      className={BOTAO}
    >
      <svg
        aria-hidden
        viewBox="0 0 24 24"
        className="size-5"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        {props.tracos.map((d) => (
          <path key={d} d={d} />
        ))}
      </svg>
    </button>
  );
}
