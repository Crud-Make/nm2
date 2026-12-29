import { getRouteApi } from "@tanstack/react-router";

import { TemplateDaConversa } from "@/features/caixa-de-entrada";
import { PainelPorContato } from "@/features/funil";
import { TelaDeMarketing } from "@/features/marketing";
import { ReunioesDeVenda } from "@/features/reuniao-de-venda";

import { LigacoesDoContato } from "../ligacoes-do-contato";

const rota = getRouteApi("/autenticada/marketing");

export function RotaMarketing() {
  const { usuario } = rota.useRouteContext();
  return (
    <TelaDeMarketing
      euId={usuario.id}
      admin={usuario.papel === "admin"}
      painel={PainelDoIndicador}
    />
  );
}

// marketing não importa funil: a rota junta o ranking ao painel do contato (spec 037-C)
function TemplateDoIndicador(p: { conversaId: string; aoFechar: () => void }) {
  const { usuario } = rota.useRouteContext();
  return <TemplateDaConversa {...p} autorNome={usuario.nome} />;
}

function PainelDoIndicador(p: { contatoId: string; aoFechar: () => void }) {
  return (
    <PainelPorContato
      {...p}
      template={TemplateDoIndicador}
      ligacoes={LigacoesDoContato}
      reunioes={ReunioesDeVenda}
    />
  );
}
