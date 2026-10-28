import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import { useUsoDoMes, type UsoDoMes as Uso } from "../api/uso";

const inteiro = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 0 });

// uso do limite mensal em %, nunca em dinheiro (spec 023); falhar aqui não trava o resto da tela
export function UsoDoMes() {
  const consulta = useUsoDoMes();
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo o uso deste mês">
        <Esqueleto className="h-4 w-72 max-w-full" />
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <div role="alert" className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        <span>Não foi possível ler o uso deste mês.</span>
        <Button
          variante="fantasma"
          className="h-7 px-2 text-xs"
          onClick={() => void consulta.refetch()}
        >
          Tentar de novo
        </Button>
      </div>
    );
  }
  return <Medidor uso={consulta.data} />;
}

function Medidor({ uso }: { uso: Uso }) {
  if (uso.bloqueado) {
    return (
      <p role="status" className="text-sm font-medium">
        O limite deste mês acabou: as conversas novas passam à equipe
      </p>
    );
  }
  // 0 é "sem teto" no contrato: não há o que mostrar
  if (uso.percentual === 0) return null;
  const texto = `${inteiro.format(uso.percentual)}%`;
  return (
    <div className="max-w-md space-y-1.5">
      <p id="uso-do-mes" className="text-sm">
        Uso do atendimento automático neste mês: <span className="tabular-nums">{texto}</span>
      </p>
      <div
        role="meter"
        aria-labelledby="uso-do-mes"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={Math.min(uso.percentual, 100)}
        aria-valuetext={texto}
        className="h-1.5 overflow-hidden rounded-full bg-muted"
      >
        <div className="h-full bg-texto-2" style={{ width: `${Math.min(uso.percentual, 100)}%` }} />
      </div>
    </div>
  );
}
