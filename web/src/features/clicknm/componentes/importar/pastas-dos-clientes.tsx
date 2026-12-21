import type { Vinculos } from "../../api/importacoes";

const LINHA = "h-7 border-b last:border-b-0";

// o que a fase vinculos ligou às pastas e o que ficou em dúvida (spec 096)
export function PastasDosClientes({ vinculos: v }: { vinculos: Vinculos }) {
  const r = v.porRegra;
  const linhas: [string, number][] = [
    ["Ligadas pelo CPF ou CNPJ", r.documento],
    ["Ligadas pelo nome da tarefa", r.nomeTarefa],
    ["Ligadas pelo nome da lista", r.nomeLista],
    ["Ligadas pela tarefa pai", r.tarefaPai],
    ["Pastas de cliente criadas", r.pastaCriada],
    ["Anexos nas pastas", v.anexosNaPasta],
    ["Docs nas pastas", v.docsNaPasta],
    ["Docs sem cliente", v.docsSemCliente],
  ];
  return (
    <div className="flex flex-col gap-2">
      <h3 className="text-[13px] font-semibold">Pastas dos clientes</h3>
      <table className="w-full max-w-md text-[13px]">
        <tbody>
          {linhas.map(([rotulo, n]) => (
            <tr key={rotulo} className={LINHA}>
              <th scope="row" className="text-left font-normal text-texto-2">
                {rotulo}
              </th>
              <td className="text-right tabular-nums">{n}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <SemCliente vinculos={v} />
    </div>
  );
}

function SemCliente({ vinculos: v }: { vinculos: Vinculos }) {
  if (v.semClienteTotal === 0) {
    return <p className="text-[13px] text-muted-foreground">Todas as tarefas têm cliente.</p>;
  }
  const resto = v.semClienteTotal - v.semCliente.length;
  return (
    <div className="flex flex-col gap-1">
      <h4 className="text-[13px] font-medium">
        Tarefas sem cliente <span className="tabular-nums">({v.semClienteTotal})</span>
      </h4>
      <p className="text-[13px] text-muted-foreground">
        Na dúvida, a tarefa não foi ligada. Diga ao Caco a qual cliente ela pertence, ou corrija a
        pasta e importe de novo.
      </p>
      <table className="w-full text-[13px]">
        <thead>
          <tr className="h-7 border-b text-xs text-muted-foreground">
            <th className="text-left font-normal">Tarefa</th>
            <th className="text-left font-normal">Motivo</th>
            <th className="text-right font-normal">Candidatos</th>
          </tr>
        </thead>
        <tbody>
          {v.semCliente.map((t) => (
            <tr key={t.idExterno} className={LINHA}>
              <td className="max-w-64 truncate">{t.nome}</td>
              <td className="text-muted-foreground">{t.motivo}</td>
              <td className="text-right tabular-nums">{t.candidatos}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {resto > 0 && <p className="text-[13px] text-muted-foreground">e mais {resto}</p>}
    </div>
  );
}
