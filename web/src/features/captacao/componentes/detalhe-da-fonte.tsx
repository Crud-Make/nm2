import { Button } from "@/ui/button";

import { useAlterarFonte, type FonteDeLead } from "../api/fontes";
import { exemploCurl, formularioHtml } from "../snippets";
import { Copiavel } from "./copiavel";
import { Historico } from "./historico";
import { Segredo } from "./segredo";

export function DetalheDaFonte({ fonte, admin }: { fonte: FonteDeLead; admin: boolean }) {
  const alterar = useAlterarFonte(fonte.id);
  return (
    <div className="mt-4 space-y-6 border-t pt-4">
      {admin ? (
        <>
          <div className="space-y-4">
            <Copiavel rotulo="URL da fonte" valor={fonte.url} />
            <Copiavel rotulo="Formulário para o site" valor={formularioHtml(fonte)} bloco />
            <Copiavel rotulo="Exemplo para Zapier e n8n" valor={exemploCurl(fonte)} bloco />
          </div>
          <div className="flex flex-wrap items-center gap-3">
            <Button
              variante="contorno"
              disabled={alterar.isPending}
              onClick={() => alterar.mutate({ ativa: !fonte.ativa })}
            >
              {fonte.ativa ? "Pausar fonte" : "Ligar fonte"}
            </Button>
            {fonte.ativa ? null : (
              <span className="text-sm text-muted-foreground">
                Pausada: a URL responde como se não existisse.
              </span>
            )}
            {alterar.isError && (
              <span role="alert" className="text-sm text-destructive">
                Não foi possível alterar a fonte.
              </span>
            )}
          </div>
          <Segredo fonte={fonte} />
        </>
      ) : null}
      <Historico id={fonte.id} />
    </div>
  );
}
