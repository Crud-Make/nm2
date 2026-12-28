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
import { Retomar } from "./retomar";
import { TabelaDaPrevia } from "./tabela-da-previa";
import { contar, erroDoCadastrado } from "./textos";

// o que a rodada faria; só a confirmação começa a gravar (spec 102, cenário 11)
export function Previa({ importacao: i }: { importacao: Importacao }) {
  if (i.previa === undefined) {
    return (
      <>
        <p className="text-[13px]">A contagem não ficou guardada. Conte de novo para ver.</p>
        <Retomar importacao={i} />
      </>
    );
  }
  return (
    <section aria-label="Prévia" className="flex flex-col gap-4">
      <p className="text-[13px] tabular-nums">
        <strong className="font-semibold">Nada foi gravado ainda.</strong> Contagem feita em{" "}
        {formatarData(i.previa.feitaEm, true)}.
      </p>
      <TabelaDaPrevia itens={i.previa.itens} />
      <GestoresSemAcesso nomes={i.previa.gestoresSemAcesso} />
      <div className="flex flex-wrap items-start gap-2">
        <Importar id={i.id} itens={i.previa.itens} />
        <Retomar importacao={i} />
      </div>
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

function Importar({ id, itens }: { id: string; itens: DadosDaPrevia["itens"] }) {
  const [confirmando, setConfirmando] = useState(false);
  const semToken = useConexaoClickUp().data?.cadastrada !== true;
  const confirmar = useConfirmarImportacao(id);
  const novos = itens.reduce((n, i) => n + i.novos, 0);
  const aAtualizar = itens.reduce((n, i) => n + i.aAtualizar, 0);
  if (novos + aAtualizar === 0) {
    return (
      <div className="flex flex-col gap-1">
        <Button className="self-start" disabled aria-describedby="sem-importaveis">
          Importar agora
        </Button>
        <p id="sem-importaveis" className="text-[13px] text-muted-foreground">
          Não há o que importar: tudo está igual, bloqueado ou pendente.
        </p>
      </div>
    );
  }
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
        aoConfirmar={() => confirmar.mutate()}
        aoCancelar={() => setConfirmando(false)}
      >
        Gravar no NM {contar(novos + aAtualizar, "item", "itens")}: {contar(novos, "novo", "novos")}{" "}
        e {aAtualizar.toLocaleString("pt-BR")} a atualizar?
      </Confirmacao>
      <ErroPerto texto={erroAoConfirmar(confirmar.error)} />
    </div>
  );
}

function erroAoConfirmar(erro: Error | null): string | undefined {
  if (ehStatus(erro, 409)) {
    return "Esta prévia não está mais à espera de confirmação ou há outra importação rodando. Confira em Importações anteriores.";
  }
  return erroDoCadastrado(erro, "Não foi possível começar a importação. Tente de novo.");
}
