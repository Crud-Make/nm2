import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useBaixarDocumento, type Formato } from "../api/exportar";

interface Props {
  id: string;
  nome: string;
  // o arquivo sai do que está gravado: grava antes o que ainda não foi
  antes: () => Promise<void>;
}

export function ExportarDocumento({ id, nome, antes }: Props) {
  const baixar = useBaixarDocumento();
  const exportar = async (formato: Formato) => {
    await antes();
    baixar.mutate({ id, nome, formato });
  };
  return (
    <>
      <Button
        variante="contorno"
        className="h-8"
        disabled={baixar.isPending}
        onClick={() => void exportar("docx").catch(() => undefined)}
      >
        Baixar Word
      </Button>
      <Button
        variante="contorno"
        className="h-8"
        disabled={baixar.isPending}
        onClick={() => void exportar("pdf").catch(() => undefined)}
      >
        Baixar PDF
      </Button>
      {baixar.isError && (
        <span role="alert" className="self-center text-xs text-destructive">
          {ehStatus(baixar.error, 503)
            ? "Não foi possível gerar o PDF agora; o Word continua disponível."
            : "Não foi possível baixar. Tente de novo."}
        </span>
      )}
    </>
  );
}
