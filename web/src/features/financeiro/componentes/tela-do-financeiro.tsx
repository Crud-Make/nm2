import { ListaDeHonorarios } from "./lista-de-honorarios";

export function TelaDoFinanceiro({ admin }: { admin: boolean }) {
  return (
    <main className="h-full min-w-0 space-y-4 overflow-y-auto p-4">
      <header>
        <h1 className="text-lg font-semibold">Financeiro</h1>
        <p className="text-sm text-muted-foreground">Honorários e parcelas</p>
      </header>
      <ListaDeHonorarios admin={admin} />
    </main>
  );
}
