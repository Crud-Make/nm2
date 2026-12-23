import { useRef } from "react";

import { Button } from "@/ui/button";

import { useImportarClickUp } from "../api/pasta-central";

// só por ação explícita do admin (autorização do Dr. Carlos, spec 077); vários arquivos de uma vez
export function ImportarClickUp({ pastaId }: { pastaId: string }) {
  const campo = useRef<HTMLInputElement>(null);
  const importar = useImportarClickUp(pastaId);
  const r = importar.data;
  return (
    <div className="space-y-1.5">
      <input
        ref={campo}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          const arquivos = [...(e.target.files ?? [])];
          e.target.value = "";
          if (arquivos.length > 0) importar.mutate(arquivos);
        }}
      />
      <Button
        variante="contorno"
        className="h-8 px-3 text-[13px]"
        disabled={importar.isPending}
        onClick={() => campo.current?.click()}
      >
        {importar.isPending ? "Importando…" : "Importar do ClickUp"}
      </Button>
      {importar.isError && (
        <p role="alert" className="text-sm text-destructive">
          A importação falhou. Nada se perde: repetir continua de onde parou.
        </p>
      )}
      {r && (
        <div role="status" className="text-sm">
          <p>
            Importado: {r.tarefas} tarefas, {r.comentarios} comentários,{" "}
            {r.documentos} documentos, {r.pendencias} pendências.
          </p>
          {r.avisos?.map((a) => (
            <p key={a} className="text-xs text-muted-foreground">
              {a}
            </p>
          ))}
        </div>
      )}
    </div>
  );
}
