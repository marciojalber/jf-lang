package parse

import (
	"fmt"
	"log"
)

type StateHandler interface {
	parse()
	setParser(*Parser)
	sendError(string)
	expected(string)
}

type StateHandlerBasic struct {
	parser *Parser
}

func (self *StateHandlerBasic) setParser(p *Parser) {
	self.parser = p
}

func (self *StateHandlerBasic) sendError(msg string) {
	mainMsg := fmt.Sprintf("Wasn't expected %s", self.parser.getToken().Val)
	if msg != "" {
		mainMsg += ". " + msg
	}

	log.Fatalf(mainMsg)
}

func (self *StateHandlerBasic) expected(msg string) {
	self.sendError("Expected " + msg + " instead.")
}
