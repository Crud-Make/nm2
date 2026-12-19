import { EstadoErro, EstadoVazio } from "@/ui/estado";

export const CAMPO = "h-9 rounded-md border border-input bg-card px-2 text-sm";

export function dinheiro(valor: number, moeda: "BRL" | "USD" = "BRL") {
  return valor.toLocaleString("pt-BR", { style: "currency", currency: moeda });
}

export function dolarDeCentavos(centavos: number) {
  return dinheiro(centavos / 100, "USD");
}

interface Consulta {
  isPending: boolean;
  isError: boolean;
  refetch: () => unknown;
}

// carregando e erro iguais nas três abas
export function EstadoDaConsulta({
  consulta,
  oQue,
}: {
  consulta: Consulta;
  oQue: string;
}) {
  if (consulta.isPending)
    return <p className="p-4 text-sm text-muted-foreground">Carregando…</p>;
  if (consulta.isError)
    return (
      <EstadoErro
        mensagem={`Não deu para carregar ${oQue}.`}
        aoTentar={() => void consulta.refetch()}
      />
    );
  return null;
}

export { EstadoVazio };
