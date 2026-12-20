import { ComprovantesAConfirmar } from "./comprovantes-a-confirmar";
import { DadosDoPix } from "./dados-do-pix";
import { ListaDeHonorarios } from "./lista-de-honorarios";
import { PainelDoFinanceiro } from "./painel-do-financeiro";

// parcela + busca vêm do link do Bom dia (spec 093): a busca acha o contrato, a parcela fica destacada
export function TelaDoFinanceiro({
  admin,
  euId,
  parcela,
  busca,
}: {
  admin: boolean;
  euId: string;
  parcela?: string;
  busca?: string;
}) {
  return (
    <main className="h-full min-w-0 space-y-4 overflow-y-auto p-4">
      <header className="flex items-start justify-between gap-2">
        <div>
          <h1 className="text-lg font-semibold">Financeiro</h1>
          <p className="text-sm text-muted-foreground">Honorários e parcelas</p>
        </div>
        <DadosDoPix admin={admin} />
      </header>
      <PainelDoFinanceiro admin={admin} euId={euId} />
      <ComprovantesAConfirmar />
      <ListaDeHonorarios admin={admin} parcela={parcela} buscaInicial={busca} />
    </main>
  );
}
