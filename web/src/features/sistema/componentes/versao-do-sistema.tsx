import { Card, CardContent, CardHeader, CardTitle } from "@/ui/card";

import { useVersao } from "../api/use-versao";

export function VersaoDoSistema() {
  return (
    <Card className="w-full max-w-sm">
      <CardHeader>
        <CardTitle>Versão do sistema</CardTitle>
      </CardHeader>
      <CardContent>
        <ConteudoVersao />
      </CardContent>
    </Card>
  );
}

function ConteudoVersao() {
  const versao = useVersao();

  if (versao.isPending) {
    return <p className="text-muted-foreground">Carregando a versão…</p>;
  }
  if (versao.isError) {
    return (
      <p role="alert" className="text-destructive">
        Não foi possível consultar a versão. Confira se a API está no ar e recarregue a página.
      </p>
    );
  }
  if (versao.data === "") {
    return <p className="text-muted-foreground">A API respondeu, mas sem versão informada.</p>;
  }
  return <code className="font-mono">{versao.data}</code>;
}
