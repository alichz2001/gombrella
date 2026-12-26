//go:build ignore

package ent

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent/dialect/sql/sqlgraph"
	"entgo.io/ent/generator"
)

// RegisterTypes is called to register the types. It's usually generated.
func RegisterTypes(g *generator.Generator) {
	g.RegisterOperationHandler((*notificator.Notificator).Update, sqlgraph.UpdateNodeHandler)
	g.RegisterOperationHandler((*notificator.Notificator).UpdateOne, sqlgraph.UpdateOneNodeHandler)
	g.RegisterOperationHandler((*notificator.Notificator).Create, sqlgraph.CreateNodeHandler)
	g.RegisterOperationHandler((*notificator.Notificator).CreateBulk, sqlgraph.CreateBulkHandler)
	g.RegisterOperationHandler((*notificator.Notificator).Delete, sqlgraph.DeleteNodeHandler)
	g.RegisterOperationHandler((*notificator.Notificator).DeleteOne, sqlgraph.DeleteOneHandler)
	g.RegisterOperationHandler((*notificator.Notificator).Get, sqlgraph.GetNodeHandler)
	g.RegisterOperationHandler((*notificator.Notificator).List, sqlgraph.QueryNodesHandler)
	g.RegisterOperationHandler((*ent.Client).TX, sqlgraph.TxHandler)
	g.RegisterOperationHandler((*ent.Client).Rollback, sqlgraph.RollbackHandler)
	g.RegisterOperationHandler((*ent.Client).Commit, sqlgraph.CommitHandler)
	g.RegisterOperationHandler(entgql.NodeResolverFor(*notificator.Notificator).Resolver, entgql.NodeResolverHandler)
}
