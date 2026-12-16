import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import {
  usePendencias,
  useResolverPendencia,
  type Pendencia,
} from "../api/pasta-central";
import { dataEHora } from "./formatos";

const TIPO: Record<Pendencia["tipo"], string> = {
  sem_processo: "Sem processo",
  divergencia: "Divergência",
  falta_documento: "Falta documento",
  cliente_novo: "Cliente novo",
  outro: "Outro",
};

// o que a importação ou o Caco não ligaram; abertas primeiro, o admin resolve num clique (spec 077, item 5)
export function AbaPendencias({
  pastaId,
  admin,
}: {
  pastaId: string;
  admin: boolean;
}) {
  const pendencias = usePendencias(pastaId);
  const resolver = useResolverPendencia(pastaId);
  if (pendencias.isPending) {
    return (
      <Carregando rotulo="Carregando pendências">
        <Esqueleto className="h-24" />
      </Carregando>
    );
  }
  if (pendencias.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as pendências. Tente de novo."
        aoTentar={() => void pendencias.refetch()}
      />
    );
  }
  if (pendencias.data.length === 0) {
    return <EstadoVazio titulo="Nenhuma pendência nesta pasta" />;
  }
  return (
    <div className="space-y-2">
      {resolver.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível resolver a pendência. Tente de novo.
        </p>
      )}
      <ul className="divide-y rounded-md border">
        {pendencias.data.map((p) => (
          <li key={p.id} className="flex items-start gap-3 p-3 text-sm">
            <div className="min-w-0 flex-1 space-y-0.5">
              <p
                className={
                  p.resolvidaEm ? "text-muted-foreground line-through" : ""
                }
              >
                {p.texto}
              </p>
              <p className="text-xs text-muted-foreground">
                {TIPO[p.tipo]} · {p.origem} · {dataEHora(p.criadaEm)}
                {p.resolvidaEm && ` · resolvida em ${dataEHora(p.resolvidaEm)}`}
              </p>
            </div>
            {admin && !p.resolvidaEm && (
              <Button
                variante="contorno"
                className="h-8"
                disabled={resolver.isPending}
                onClick={() => resolver.mutate(p.id)}
              >
                Resolver
              </Button>
            )}
          </li>
        ))}
      </ul>
    </div>
  );
}
