import { ehStatus } from "@/api/erro";
import { Esqueleto } from "@/ui/estado";

import { useCalculo } from "../../api/planilha";
import { Cabecalho } from "../campos";
import { CalculosRecentes } from "./calculos-recentes";
import { FormularioDoCalculo } from "./formulario-do-calculo";
import { ResultadoDoCalculo } from "./resultado-do-calculo";
import { usePlanilha, type Planilha } from "./use-planilha";

/*
 * Planilha de cálculo da spec 094: formulário genérico montado pelo catálogo do servidor, o mesmo
 * para o previdenciário, os alimentos e o cível.
 * O layout definitivo fica para a spec de design; aqui só o funcional, com os componentes de sempre.
 */
export function PlanilhaDeCalculo({ tipoInicial = null }: { tipoInicial?: string | null }) {
  const p = usePlanilha(tipoInicial);
  return (
    <div className="space-y-4">
      <div className="space-y-4 rounded-lg border bg-card p-4">
        <Cabecalho
          titulo="Planilha de cálculo"
          subtitulo="Preencha o formulário do tipo; a conta, os critérios e os arquivos saem do servidor"
        />
        <Catalogo p={p} />
      </div>
      <CalculoAberto p={p} />
      <CalculosRecentes aberto={p.aberto} aoAbrir={p.setAberto} />
    </div>
  );
}

function Catalogo({ p }: { p: Planilha }) {
  const { catalogo } = p;
  if (catalogo.isPending) {
    return (
      <div role="status" aria-label="Carregando os tipos de cálculo" className="space-y-3">
        <Esqueleto className="h-9 w-full" />
        <div className="grid gap-3 sm:grid-cols-2">
          {[0, 1, 2, 3].map((i) => (
            <Esqueleto key={i} className="h-14 w-full" />
          ))}
        </div>
      </div>
    );
  }
  if (catalogo.isError) {
    return (
      <p role="alert" className="text-xs text-destructive">
        Não foi possível carregar os tipos de cálculo.{" "}
        <button type="button" className="underline" onClick={() => void catalogo.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (p.tipo === undefined) {
    return (
      <p className="text-sm text-muted-foreground">Nenhum tipo de cálculo disponível ainda.</p>
    );
  }
  return <FormularioDoCalculo p={p} catalogo={catalogo.data} tipo={p.tipo} />;
}

function CalculoAberto({ p }: { p: Planilha }) {
  const calculo = useCalculo(p.aberto);
  if (p.aberto === null) return null;
  if (calculo.isPending) {
    return (
      <div
        role="status"
        aria-label="Abrindo o cálculo"
        className="space-y-3 rounded-lg border bg-card p-4"
      >
        <Esqueleto className="h-5 w-2/3" />
        <Esqueleto className="h-9 w-48" />
        <Esqueleto className="h-40 w-full" />
      </div>
    );
  }
  if (calculo.isError) {
    const texto = ehStatus(calculo.error, 404)
      ? "Este cálculo não foi encontrado; pode ser de outro escritório."
      : "Não foi possível abrir o cálculo. Tente de novo.";
    return (
      <p role="alert" className="text-xs text-destructive">
        {texto}
      </p>
    );
  }
  const aberto = calculo.data;
  return <ResultadoDoCalculo calculo={aberto} aoRefazer={() => p.refazer(aberto)} />;
}
