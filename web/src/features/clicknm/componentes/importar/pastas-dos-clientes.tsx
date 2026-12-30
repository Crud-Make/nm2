import type { Vinculos } from "../../api/importacoes";
import { LinkDoClickUp } from "./link-do-clickup";

const LINHA = "h-7 border-b last:border-b-0";

// o que a fase vinculos ligou às pastas e o que ficou em dúvida (spec 100)
export function PastasDosClientes({ vinculos: v }: { vinculos: Vinculos }) {
  const r = v.porRegra;
  // o relatório guardado antes destes dois campos vem sem eles
  const anexosRetidos = v.anexosRetidos ?? 0;
  const docsRetidos = v.docsRetidos ?? 0;
  const linhas: [string, number][] = [
    ["Ligadas pelo CPF ou CNPJ", r.documento],
    ["Ligadas pelo nome da tarefa", r.nomeTarefa],
    ["Ligadas pelo nome da lista", r.nomeLista],
    ["Ligadas pela tarefa pai", r.tarefaPai],
    ["Pastas de cliente criadas", r.pastaCriada],
    ["Anexos nas pastas", v.anexosNaPasta],
    ["Anexos retidos por espaço fechado", anexosRetidos],
    ["Docs nas pastas", v.docsNaPasta],
    ["Docs sem cliente", v.docsSemCliente],
    ["Docs retidos por espaço fechado", docsRetidos],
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
      {anexosRetidos + docsRetidos > 0 && <ComoLevarOsRetidos />}
      <DocsSemPasta vinculos={v} />
      <SemCliente vinculos={v} />
    </div>
  );
}

// o espaço importado nasce fechado, e a pasta do cliente é da equipe toda (specs 100 e 102)
function ComoLevarOsRetidos() {
  return (
    <p className="text-[13px] text-muted-foreground">
      Para levar o que ficou retido, edite o espaço no NM, desmarque Privado e use Trazer o que
      mudou. Toda a equipe passa a ver o espaço, e o que é privado no ClickUp volta a fechar. O
      ClickUp não informa quando só o Doc é privado: antes de abrir, confira os Docs do espaço.
    </p>
  );
}

// o Doc solto no workspace não é lido: só entra no "e mais" (spec 102, cenário 18)
function DocsSemPasta({ vinculos: v }: { vinculos: Vinculos }) {
  // o relatório guardado antes do cenário 18 vem sem a lista
  const docs = v.docsSemPasta ?? [];
  if (docs.length === 0) return null;
  const resto = v.docsSemCliente - docs.length;
  return (
    <div className="flex flex-col gap-1">
      <h4 className="text-[13px] font-medium">Docs sem pasta</h4>
      <ul className="text-[13px]">
        {docs.map((d) => (
          <li key={d.url} className="flex min-h-7 items-center gap-2">
            <span className="min-w-0 truncate">{d.nome}</span>
            <LinkDoClickUp url={d.url} />
          </li>
        ))}
      </ul>
      {resto > 0 && <p className="text-[13px] text-muted-foreground">e mais {resto}</p>}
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
        pasta e use Trazer o que mudou.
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
