package server

func (s *Server) cuHelperPath() string {
	if p, ok := s.helperPathCandidates(); ok && p != nil {
		return *p
	}
	return ""
}
