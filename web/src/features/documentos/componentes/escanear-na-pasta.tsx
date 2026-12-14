import type { PastaDoGuardar } from "../api/guardar";
import { EscanerDocumento } from "./escaner/escaner-documento";
import { GuardarNaPasta } from "./guardar-na-pasta";

interface Props {
  pasta: PastaDoGuardar;
  aoFechar: () => void;
}

// "Escanear" de dentro da pasta (NM ONE ClientePastaPage.tsx:445): o PDF já vai para esta pasta
export function EscanearNaPasta({ pasta, aoFechar }: Props) {
  const guardar = (pdf: { blob: Blob; nome: string }, origem: "celular" | "scanner") => (
    <GuardarNaPasta
      key={pdf.nome}
      arquivo={pdf.blob}
      nomeSugerido={pdf.nome}
      origem={origem}
      pastaInicial={pasta}
      aoAbrirPasta={aoFechar}
    />
  );
  return <EscanerDocumento aoFechar={aoFechar} guardar={guardar} />;
}
