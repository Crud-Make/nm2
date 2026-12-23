import { Button } from "@/ui/button";

import {
  mensagemDoErro,
  useUpdateRecebimentoStatus,
  type Recebimento,
  type StatusRecebimento,
} from "../api/recebimentos";
import { dinheiro } from "../formatacao";
import { calcularPrazo, rotuloDoPrazo } from "../prazo";
import { referencia, rotuloDoTipo } from "../rotulos";

const FALHA = "Não foi possível mudar o status. Tente de novo.";

export function LinhaDoRecebimento({
  recebimento,
}: {
  recebimento: Recebimento;
}) {
  const prazo = calcularPrazo(recebimento);
  const mudar = useUpdateRecebimentoStatus();
  const marcar = (status: StatusRecebimento) =>
    mudar.mutate({ id: recebimento.id, status, chave: crypto.randomUUID() });
  return (
    <tr className="h-9 border-b border-border whitespace-nowrap last:border-b-0 hover:bg-pairar">
      <td
        className="max-w-56 truncate px-3 py-1 font-medium"
        title={recebimento.cliente.nome}
      >
        {recebimento.cliente.nome}
      </td>
      <td className="px-3 py-1 font-mono text-xs">{referencia(recebimento)}</td>
      <td className="px-3 py-1">{rotuloDoTipo(recebimento)}</td>
      <td className="px-3 py-1 text-right tabular-nums">
        {dinheiro(recebimento.valorAguardandoCentavos)}
      </td>
      <CelulaDoPrazo atrasado={prazo.atrasado} rotulo={rotuloDoPrazo(prazo)} />
      <td className="px-3 py-1 text-muted-foreground">
        {recebimento.responsavel?.nome ?? "—"}
      </td>
      <td className="px-3 py-1 text-right print:hidden">
        <Acoes pendente={mudar.isPending} aoMarcar={marcar} />
        {mudar.isError && (
          <p role="alert" className="mt-1 text-xs text-destructive">
            {mensagemDoErro(mudar.error, FALHA)}
          </p>
        )}
      </td>
    </tr>
  );
}

function CelulaDoPrazo(p: { atrasado: boolean; rotulo: string }) {
  const classe = p.atrasado ? "text-destructive" : "text-muted-foreground";
  return <td className={`px-3 py-1 text-xs ${classe}`}>{p.rotulo}</td>;
}

function Acoes(p: {
  pendente: boolean;
  aoMarcar: (status: StatusRecebimento) => void;
}) {
  return (
    <div className="flex justify-end gap-1">
      <Button
        className="h-7 px-2 text-xs"
        disabled={p.pendente}
        onClick={() => p.aoMarcar("pago")}
      >
        Marcar pago
      </Button>
      <Button
        variante="contorno"
        className="h-7 px-2 text-xs"
        disabled={p.pendente}
        onClick={() => p.aoMarcar("cancelado")}
      >
        Marcar cancelado
      </Button>
    </div>
  );
}
