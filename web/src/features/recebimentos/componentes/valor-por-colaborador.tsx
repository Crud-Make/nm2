import { dinheiro } from "../formatacao";

export function ValorPorColaborador({
  itens,
}: {
  itens: { nome: string; valor: number }[];
}) {
  return (
    <section className="space-y-2 border-t border-border pt-4">
      <h2 className="text-sm font-medium">Valor por colaborador</h2>
      {itens.length === 0 ? (
        <p className="text-sm text-muted-foreground">Nenhum registro ainda.</p>
      ) : (
        <ul className="space-y-1 text-sm">
          {itens.map((item) => (
            <li
              key={item.nome}
              className="flex items-center justify-between gap-3"
            >
              <span className="truncate">{item.nome}</span>
              <span className="shrink-0 text-muted-foreground tabular-nums">
                {dinheiro(item.valor)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
