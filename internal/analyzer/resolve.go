package analyzer

func (p *Project) ResolveStruct(name string) *ParsedStruct {
	if structInfo, ok := p.Structs[name]; ok {
		return &structInfo
	}

	return nil
}
