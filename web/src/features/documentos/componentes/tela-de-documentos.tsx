import { useState } from "react";

import { Button } from "@/ui/button";

import type { OrigemDoDocumento } from "../api/guardar";
import { ConversorDocumentos } from "./conversor/conversor-documentos";
import { EscanerDocumento } from "./escaner/escaner-documento";
import { GuardarNaPasta } from "./guardar-na-pasta";

interface Props {
  aoAbrirPasta: (pastaId: string) => void;
}

// Escanear e Converter (NM ONE AcoesDeDocumentoNoTopo.tsx), com o "Guardar na pasta" no fim.
export function TelaDeDocumentos({ aoAbrirPasta }: Props) {
  const [aberto, setAberto] = useState<"escaner" | "conversor" | null>(null);
  const fechar = () => setAberto(null);
  const abrirPasta = (id: string) => {
    fechar();
    aoAbrirPasta(id);
  };

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-col gap-4 p-4 sm:p-6">
      <div>
        <h1 className="text-lg font-semibold">Documentos</h1>
        <p className="text-sm text-muted-foreground">
          Escaneie ou converta no navegador e guarde o PDF na pasta do cliente.
        </p>
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <Opcao
          titulo="Escanear documento"
          descricao="Fotografe as páginas, ajuste e gere um PDF."
          aoEscolher={() => setAberto("escaner")}
        />
        <Opcao
          titulo="Imagem para PDF"
          descricao="Junte fotos JPG, PNG ou WEBP num PDF só."
          aoEscolher={() => setAberto("conversor")}
        />
      </div>
      {aberto !== null && <Ferramenta qual={aberto} aoFechar={fechar} aoAbrirPasta={abrirPasta} />}
    </main>
  );
}

interface PropsDaFerramenta {
  qual: "escaner" | "conversor";
  aoFechar: () => void;
  aoAbrirPasta: (pastaId: string) => void;
}

// a origem do anexo: o scanner diz se foi pelo celular; o conversor recebe arquivo (upload)
function Ferramenta({ qual, aoFechar, aoAbrirPasta }: PropsDaFerramenta) {
  const guardar = (pdf: { blob: Blob; nome: string }, origem: OrigemDoDocumento) => (
    <GuardarNaPasta
      key={pdf.nome}
      arquivo={pdf.blob}
      nomeSugerido={pdf.nome}
      origem={origem}
      aoAbrirPasta={aoAbrirPasta}
    />
  );
  return qual === "escaner" ? (
    <EscanerDocumento aoFechar={aoFechar} guardar={guardar} />
  ) : (
    <ConversorDocumentos
      aoFechar={aoFechar}
      guardar={(resultado) => guardar(resultado, "upload")}
    />
  );
}

function Opcao(props: { titulo: string; descricao: string; aoEscolher: () => void }) {
  return (
    <div className="flex flex-col gap-2 rounded-lg border p-4">
      <p className="text-sm font-medium">{props.titulo}</p>
      <p className="text-xs text-muted-foreground">{props.descricao}</p>
      <Button variante="contorno" className="mt-1 self-start" onClick={props.aoEscolher}>
        Abrir
      </Button>
    </div>
  );
}
