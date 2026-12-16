import { Carregando, Esqueleto } from "@/ui/estado";

import { useTestemunhas } from "../../api/testemunhas";

export function TestemunhasDaGaveta({ audienciaId }: { audienciaId: string }) {
  const lista = useTestemunhas(audienciaId);
  return (
    <section aria-labelledby="titulo-testemunhas" className="space-y-2">
      <h3 id="titulo-testemunhas" className="text-sm font-semibold">
        Testemunhas
      </h3>
      {lista.isPending ? (
        <Carregando rotulo="Carregando testemunhas">
          <Esqueleto className="h-10 w-full" />
        </Carregando>
      ) : lista.isError ? (
        <p className="text-sm text-destructive">
          Não foi possível carregar as testemunhas.{" "}
          <button type="button" className="underline" onClick={() => void lista.refetch()}>
            Tentar de novo
          </button>
        </p>
      ) : lista.data.length === 0 ? (
        <p className="text-sm text-muted-foreground">Nenhuma testemunha cadastrada.</p>
      ) : (
        <ul className="divide-y divide-(--agenda-linha) rounded-md border border-(--agenda-linha)">
          {lista.data.map((t) => (
            <li key={t.id} className="flex items-baseline justify-between gap-3 px-3 py-2 text-sm">
              <span className="font-medium">{t.nome}</span>
              <span className="truncate text-xs text-(--agenda-suave)">
                {t.relacaoComCliente ?? "Relação não informada"}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
