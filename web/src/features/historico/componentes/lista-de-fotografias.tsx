import { cn } from "cn";

import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useFotografias } from "../api/fotografias";
import type { Fotografia } from "../api/tipos";
import { dataEHora, ESTADOS, nomeDoUsuario, numero } from "../formatacao";

interface Props {
  aberta: string | undefined;
  aoAbrir: (id: string) => void;
}

export function ListaDeFotografias({ aberta, aoAbrir }: Props) {
  const lista = useFotografias();
  if (lista.isPending)
    return (
      <Carregando rotulo="Lendo as fotografias">
        <Esqueleto className="h-24 w-full" />
      </Carregando>
    );
  if (lista.isError)
    return <EstadoErro mensagem={lista.error.message} aoTentar={() => void lista.refetch()} />;
  if (lista.data.length === 0)
    return (
      <EstadoVazio titulo="Nenhuma fotografia carregada">
        Carregue o arquivo .jsonl do ClickUp com os valores da conferência.
      </EstadoVazio>
    );
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="text-left text-xs text-muted-foreground">
          <tr className="border-b">
            <th className="py-1.5 pr-3 font-medium">Estado</th>
            <th className="py-1.5 pr-3 font-medium">Arquivo</th>
            <th className="py-1.5 pr-3 text-right font-medium">Linhas</th>
            <th className="py-1.5 pr-3 text-right font-medium">IDs</th>
            <th className="py-1.5 pr-3 font-medium">SHA256</th>
            <th className="py-1.5 pr-3 font-medium">Carregada em</th>
            <th className="py-1.5 font-medium">Por</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {lista.data.map((f) => (
            <Linha key={f.id} f={f} aberta={aberta === f.id} aoAbrir={() => aoAbrir(f.id)} />
          ))}
        </tbody>
      </table>
    </div>
  );
}

function Linha({ f, aberta, aoAbrir }: { f: Fotografia; aberta: boolean; aoAbrir: () => void }) {
  return (
    <tr className={cn(aberta && "bg-[#9dd5fa]/15")}>
      <td className="py-1.5 pr-3">
        {ESTADOS[f.estado]}
        {f.referencia && <span className="ml-1 text-xs font-medium">· referência</span>}
      </td>
      <td className="py-1.5 pr-3">
        <button
          type="button"
          className="text-left underline-offset-2 hover:underline"
          onClick={aoAbrir}
        >
          {f.nomeArquivo}
        </button>
      </td>
      <td className="py-1.5 pr-3 text-right tabular-nums">{numero(f.linhas)}</td>
      <td className="py-1.5 pr-3 text-right tabular-nums">{numero(f.idsDistintos)}</td>
      <td className="py-1.5 pr-3 font-mono text-xs" title={f.sha256}>
        {f.sha256.slice(0, 12)}
      </td>
      <td className="py-1.5 pr-3 tabular-nums">{dataEHora(f.criadaEm)}</td>
      <td className="py-1.5">{nomeDoUsuario(f.carregadaPor, f.carregadaPorNome)}</td>
    </tr>
  );
}
