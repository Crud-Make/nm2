import { Button } from "@/ui/button";

import { useBaixarDocx } from "../api/minuta";

function nomeDoArquivo(titulo: string): string {
  return `${titulo.replace(/[\\/:*?"<>|]/g, "").trim() || "minuta"}.docx`;
}

export function Exportar({ minutaId, titulo }: { minutaId: string; titulo: string }) {
  const docx = useBaixarDocx(minutaId);

  function baixar() {
    docx.mutate(undefined, {
      onSuccess: (arquivo) => {
        const url = URL.createObjectURL(arquivo);
        const link = document.createElement("a");
        link.href = url;
        link.download = nomeDoArquivo(titulo);
        link.click();
        // o navegador precisa do endereço até começar a baixar
        setTimeout(() => URL.revokeObjectURL(url), 1000);
      },
    });
  }

  return (
    <div className="flex flex-col items-end gap-1">
      <div className="flex gap-2">
        <Button variante="contorno" className="h-8" disabled={docx.isPending} onClick={baixar}>
          {docx.isPending ? "Gerando .docx" : "Baixar .docx"}
        </Button>
        <Button variante="contorno" className="h-8" onClick={() => window.print()}>
          Salvar como PDF
        </Button>
      </div>
      {docx.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não deu para gerar o .docx. Tente de novo em instantes.
        </p>
      )}
    </div>
  );
}
