import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { useConexaoClickUp } from "../../api/conexao-clickup";
import {
  useConfirmarImportacao,
  type Importacao,
  type Previa as DadosDaPrevia,
} from "../../api/importacoes";
import { formatarData } from "../../datas";
import { ErroPerto } from "../erro-perto";
import { Confirmacao } from "./confirmacao";
import { TabelaDaPrevia } from "./tabela-da-previa";
import { contar, erroDoCadastrado } from "./textos";

// o que a rodada faria; só a confirmação começa a gravar (spec 102, cenário 11)
export function Previa({ importacao: i }: { importacao: Importacao }) {
  if (i.previa === undefined) {
    return <p className="text-[13px]">A contagem não ficou guardada. Conte de novo para ver.</p>;
  }
  return (
    <section aria-label="Prévia" className="flex flex-col gap-4">
      <p className="text-[13px] tabular-nums">
        <strong className="font-semibold">Nada foi gravado ainda.</strong> Contagem feita em{" "}
        {formatarData(i.previa.feitaEm, true)}.
      </p>
      <TabelaDaPrevia itens={i.previa.itens} />
      <p className="text-[13px] text-muted-foreground">
        Esta contagem não inclui os Docs nem as ligações às pastas dos clientes. Eles entram ao
        importar, mesmo sem tarefa nova, e saem no relatório.
      </p>
      <GestoresSemAcesso nomes={i.previa.gestoresSemAcesso} />
    </section>
  );
}

function GestoresSemAcesso({ nomes }: { nomes: string[] }) {
  if (nomes.length === 0) return null;
  return (
    <div className="border-l-2 border-atencao pl-3 text-[13px]">
      <p>
        Estas pessoas vão ver os espaços importados, embora não tenham acesso no ClickUp, porque
        gestores e administradores veem todos os espaços do NM:
      </p>
      <p className="font-medium">{nomes.join(", ")}</p>
    </div>
  );
}

interface ImportarProps {
  id: string;
  itens: DadosDaPrevia["itens"];
  indexarNoCaco: boolean;
}

export function ImportarAgora({ id, itens, indexarNoCaco }: ImportarProps) {
  const [confirmando, setConfirmando] = useState(false);
  const semToken = useConexaoClickUp().data?.cadastrada !== true;
  const confirmar = useConfirmarImportacao(id);
  if (!confirmando) {
    return (
      <Button className="self-start" disabled={semToken} onClick={() => setConfirmando(true)}>
        Importar agora
      </Button>
    );
  }
  return (
    <div className="flex w-full flex-col gap-2">
      <Confirmacao
        confirmar="Confirmar e importar"
        enviando={confirmar.isPending}
        aoConfirmar={() => confirmar.mutate(indexarNoCaco)}
        aoCancelar={() => setConfirmando(false)}
      >
        {perguntar(itens)}
        {indexarNoCaco && (
          <strong className="font-semibold">
            {" "}
            O histórico, os anexos e os Docs dos espaços abertos no NM também vão para a memória do
            Caco, que usa um serviço externo.
          </strong>
        )}
      </Confirmacao>
      <ErroPerto texto={erroAoConfirmar(confirmar.error)} />
    </div>
  );
}

// contagem zerada ainda tem o que fazer: as pastas dos clientes e os Docs não são contados (spec 100)
function perguntar(itens: DadosDaPrevia["itens"]): string {
  const novos = itens.reduce((n, i) => n + i.novos, 0);
  const aAtualizar = itens.reduce((n, i) => n + i.aAtualizar, 0);
  const total = novos + aAtualizar;
  if (total === 0) {
    return "Nenhum item novo ou mudado para gravar. Ligar às pastas dos clientes e trazer os Docs?";
  }
  return `Gravar no NM ${contar(total, "item", "itens")}: ${contar(novos, "novo", "novos")} e ${aAtualizar.toLocaleString("pt-BR")} a atualizar?`;
}

function erroAoConfirmar(erro: Error | null): string | undefined {
  if (ehStatus(erro, 409)) {
    return "Esta prévia não está mais à espera de confirmação ou há outra importação rodando. Confira em Importações anteriores.";
  }
  return erroDoCadastrado(erro, "Não foi possível começar a importação. Tente de novo.");
}
