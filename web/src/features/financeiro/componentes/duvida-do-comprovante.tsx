import { Button } from "@/ui/button";

import type { Comprovante, Duvida } from "../api/comprovantes";
import { diaDoPagamento, dinheiro } from "../formatacao";

type Repetido = NonNullable<Comprovante["repetido"]>;

function textoDoValor(d: Duvida) {
  const parcela = dinheiro(d.valorParcelaCentavos ?? 0);
  return d.valorComprovanteCentavos === undefined
    ? `Não deu para ler o valor do comprovante. A parcela é de ${parcela}.`
    : `O comprovante é de ${dinheiro(d.valorComprovanteCentavos)} e a parcela é de ${parcela}.`;
}

function textoDoRepetido({ mesmaImagem, confirmadoEm, cliente, parcela: p }: Repetido) {
  const dia = diaDoPagamento(confirmadoEm);
  const inicio = mesmaImagem
    ? `Esta imagem já foi confirmada em ${dia}`
    : `Pode ser o mesmo pagamento confirmado em ${dia}`;
  const destino =
    p === undefined
      ? "ficou como recebimento avulso"
      : `baixou a parcela ${p.numero} de ${p.descricao} (${dinheiro(p.valorCentavos)})`;
  return `${inicio}, que ${destino}, de ${cliente}.`;
}

type Props = {
  repetido: Repetido | undefined;
  // o 409 do confirmar; sem ele, só o aviso que já veio na lista
  duvida: Duvida | undefined;
  avulso: boolean;
  ocupado: boolean;
  aoConfirmar: () => void;
};

export function DuvidaDoComprovante({ repetido, duvida, avulso, ocupado, aoConfirmar }: Props) {
  const outro = duvida?.repetido ?? repetido;
  const valor = duvida?.duvidas?.includes("valor_diferente") === true;
  if (duvida === undefined && outro === undefined) return null;
  return (
    <div
      role={duvida === undefined ? undefined : "alert"}
      className="flex flex-wrap items-center gap-2 rounded-md bg-atencao-fundo px-2 py-1.5 text-xs text-atencao lg:col-span-full"
    >
      <div className="min-w-0 flex-1 basis-64 space-y-0.5">
        {duvida !== undefined && valor ? (
          <p>{textoDoValor(duvida)} Se não for desta parcela, escolha outra ou Avulso.</p>
        ) : null}
        {outro !== undefined ? <p>{textoDoRepetido(outro)} Se for repetido, descarte.</p> : null}
      </div>
      {duvida !== undefined ? (
        <Button variante="contorno" tamanho="compacto" disabled={ocupado} onClick={aoConfirmar}>
          {avulso ? "Confirmar avulso mesmo assim" : "Baixar a parcela mesmo assim"}
        </Button>
      ) : null}
    </div>
  );
}
