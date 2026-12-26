package router

import (
	"github.com/gin-gonic/gin"
	"github.com/lemondseven/girl-band-oshi-server/internal/domain"
	handler "github.com/lemondseven/girl-band-oshi-server/internal/handlers"
)

func CharactersRouter(r *gin.Engine, characterService domain.CharacterService) {
	c := handler.NewCharacter(characterService)

	character := r.Group("/characters")
	{
		character.GET("", c.GetList)
		character.GET("/:id", c.GetById)
	}
}
