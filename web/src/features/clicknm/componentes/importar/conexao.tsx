import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useEu } from "../../api/comentarios";
import { useConexaoClickUp, useRemoverToken, type ConexaoClickUp } from "../../api/conexao-clickup";
import { formatarData } from "../../datas";
import { ErroPerto } from "../erro-perto";
import { CampoDoToken } from "./campo-do-token";
import { Confirmacao } from "./confirmacao";

// o token do escritório: o administrador cadastra uma vez, o gestor usa sem ver (spec 102, cenário 12)
export function Conexao() {
  const conexao = useConexaoClickUp();
  const eu = useEu();
  return (
    <section aria-label="Token do ClickUp" className="flex flex-col gap-2 border-b pb-5">
      <h2 className="text-[14px] font-semibold">Token do ClickUp</h2>
      {conexao.isError || eu.isError ? (
        <EstadoErro
          mensagem="Não foi possível ver o token cadastrado."
          aoTentar={() => {
            if (conexao.isError) void conexao.refetch();
            if (eu.isError) void eu.refetch();
          }}
        />
      ) : conexao.isPending || eu.isPending ? (
        <Carregando rotulo="Carregando o token do ClickUp">
          <Esqueleto className="h-9" />
        </Carregando>
      ) : (
        <Cadastro conexao={conexao.data} admin={eu.data.papel === "admin"} />
      )}
    </section>
  );
}

function Cadastro({ conexao, admin }: { conexao: ConexaoClickUp; admin: boolean }) {
  const [acao, setAcao] = useState<"trocar" | "remover">();
  const encerrar = () => setAcao(undefined);
  if (!conexao.cadastrada) {
    return admin ? (
      <CampoDoToken />
    ) : (
      <p className="text-[13px]">Peça ao administrador para cadastrar o token.</p>
    );
  }
  return (
    <>
      <p className="text-[13px] tabular-nums">{descrever(conexao)}</p>
      {admin && acao === undefined && (
        <div className="flex gap-2">
          <Button variante="contorno" onClick={() => setAcao("trocar")}>
            Trocar token
          </Button>
          <Button variante="contorno" onClick={() => setAcao("remover")}>
            Remover token
          </Button>
        </div>
      )}
      {acao === "trocar" && <CampoDoToken aoGuardar={encerrar} aoCancelar={encerrar} />}
      {acao === "remover" && <Remover aoEncerrar={encerrar} />}
    </>
  );
}

function descrever(c: ConexaoClickUp): string {
  const por = c.cadastradaPor === undefined ? "" : `, por ${c.cadastradaPor}`;
  const em = c.cadastradaEm === undefined ? "" : ` em ${formatarData(c.cadastradaEm, true)}`;
  return `Token cadastrado, final ${c.tokenFinal ?? "não informado"}${por}${em}.`;
}

function Remover({ aoEncerrar }: { aoEncerrar: () => void }) {
  const remover = useRemoverToken();
  const erro =
    remover.error === null
      ? undefined
      : ehStatus(remover.error, 409)
        ? "Há uma importação na fila ou rodando. Espere terminar para remover o token."
        : "Não foi possível remover o token. Confira a conexão e tente de novo.";
  return (
    <>
      <Confirmacao
        confirmar="Confirmar e remover"
        enviando={remover.isPending}
        aoConfirmar={() => remover.mutate(undefined, { onSuccess: aoEncerrar })}
        aoCancelar={aoEncerrar}
      >
        Remover o token? Também apaga os tokens guardados nas importações: sem cadastrar outro,
        nenhuma roda de novo. O que já foi importado continua no NM.
      </Confirmacao>
      <ErroPerto texto={erro} />
    </>
  );
}
