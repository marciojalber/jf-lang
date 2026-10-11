package parse

type StateHandler interface {
	parse()
	setParser(*Parser)
}

type StateHandlerBasic struct {
	parser *Parser
}

func (self *StateHandlerBasic) setParser(p *Parser) {
	self.parser = p
}
