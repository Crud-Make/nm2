import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useDesvincularAcervo } from "../api/acervo";
import { useHistoricoImportado } from "../api/pasta-central";
import { VincularDoAcervo } from "./vincular-do-acervo";
import { dataEHora } from "./formatos";

// tarefas e documentos importados do Drive e do ClickUp que citam o cliente; abrir mostra o texto, sem editar
export function HistoricoImportado({ pastaId }: { pastaId: string }) {
  const importado = useHistoricoImportado(pastaId);
  const desvincular = useDesvincularAcervo(pastaId);
  let corpo;
  if (importado.isPending) {
    corpo = (
      <Carregando rotulo="Carregando histórico importado">
        <Esqueleto className="h-16" />
      </Carregando>
    );
  } else if (importado.isError) {
    corpo = (
      <EstadoErro
        mensagem="Não foi possível carregar o histórico importado. Tente de novo."
        aoTentar={() => void importado.refetch()}
      />
    );
  } else if (importado.data.length === 0) {
    corpo = (
      <p className="text-sm text-muted-foreground">Nenhum arquivo importado cita este cliente.</p>
    );
  } else {
    corpo = (
      <ul className="mt-3 divide-y rounded-md border">
        {importado.data.map((f) => (
          <li key={f.id} className="p-3 text-sm">
            <details>
              <summary className="flex cursor-pointer gap-3">
                <span className="w-32 shrink-0 text-xs text-muted-foreground tabular-nums">
                  {dataEHora(f.criadaEm)}
                </span>
                <span className="min-w-0 truncate font-medium">{f.nome}</span>
              </summary>
              <pre className="mt-2 max-h-96 overflow-auto rounded bg-muted p-3 text-xs whitespace-pre-wrap">
                {f.texto || "Sem texto extraído."}
              </pre>
              <Button
                variante="fantasma"
                className="mt-2 h-7"
                disabled={desvincular.isPending}
                onClick={() => desvincular.mutate(f.id)}
              >
                Desvincular da pasta
              </Button>
            </details>
          </li>
        ))}
      </ul>
    );
  }
  return (
    <section aria-labelledby="titulo-historico-importado" className="mt-6">
      <h3 id="titulo-historico-importado" className="mb-2 text-sm font-semibold">
        Histórico importado
      </h3>
      <VincularDoAcervo pastaId={pastaId} />
      {corpo}
    </section>
  );
}
