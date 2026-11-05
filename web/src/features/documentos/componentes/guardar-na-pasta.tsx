import { useState } from "react";

import {
  useGuardarDocumento,
  useItensPendentes,
  type Guardado,
  type OrigemDoDocumento,
  type PastaEncontrada,
} from "../api/guardar";
import {
  BotaoDeGuardar,
  BuscaDePasta,
  Cabecalho,
  CampoDoNome,
  Guardou,
  ItensPendentes,
  PastaEscolhida,
} from "./pecas-do-guardar";

interface Props {
  arquivo: Blob;
  nomeSugerido: string;
  origem: OrigemDoDocumento;
  aoAbrirPasta: (pastaId: string) => void;
}

const semExtensao = (nome: string) => nome.replace(/\.pdf$/i, "");

function useGuardarNaPasta({ arquivo, nomeSugerido, origem }: Omit<Props, "aoAbrirPasta">) {
  const guardar = useGuardarDocumento();
  const [nome, setNome] = useState(semExtensao(nomeSugerido));
  const [pasta, setPasta] = useState<PastaEncontrada | null>(null);
  const [itemId, setItemId] = useState<string | null>(null);
  const [feito, setFeito] = useState<{ guardado: Guardado; item?: string } | null>(null);
  const pendentes = useItensPendentes(pasta?.id).data ?? [];
  const nomeFinal = `${nome.trim() || "Documento"}.pdf`;
  const trocarPasta = (nova: PastaEncontrada | null) => {
    setPasta(nova);
    setItemId(null);
  };
  const aoGuardar = () => {
    if (pasta === null) return;
    const item = pendentes.find((p) => p.id === itemId)?.rotulo;
    guardar.mutate(
      { pastaId: pasta.id, arquivo, nome: nomeFinal, origem, itemId },
      { onSuccess: (guardado) => setFeito({ guardado, item }) },
    );
  };
  return {
    guardar,
    nome,
    setNome,
    pasta,
    trocarPasta,
    itemId,
    setItemId,
    feito,
    pendentes,
    nomeFinal,
    aoGuardar,
  };
}

// "Onde guardar?" depois de escanear ou converter (NM ONE src/components/documentos/GuardarNaPasta.tsx).
export function GuardarNaPasta({ aoAbrirPasta, ...props }: Props) {
  const g = useGuardarNaPasta(props);
  const { pasta, feito, guardar } = g;
  if (feito && pasta) {
    return <Guardou nome={g.nomeFinal} pasta={pasta} feito={feito} aoAbrirPasta={aoAbrirPasta} />;
  }
  return (
    <div className="flex flex-col gap-4">
      <Cabecalho />
      <CampoDoNome nome={g.nome} aoMudar={g.setNome} />
      {pasta ? (
        <PastaEscolhida pasta={pasta} aoTrocar={() => g.trocarPasta(null)} />
      ) : (
        <BuscaDePasta aoEscolher={g.trocarPasta} />
      )}
      {pasta && g.pendentes.length > 0 && (
        <ItensPendentes itens={g.pendentes} escolhido={g.itemId} aoEscolher={g.setItemId} />
      )}
      <BotaoDeGuardar
        pasta={pasta}
        guardando={guardar.isPending}
        erro={guardar.isError ? guardar.error : null}
        aoGuardar={g.aoGuardar}
      />
    </div>
  );
}
