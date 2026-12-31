local SCORE = {}
SCORE.current_score = 0 

function SCORE.add_score(num)
	SCORE.current_score = SCORE.current_score + num
	print('CURRENT_SCORE: '.. SCORE.current_score)
end

function SCORE.reset_score()
	SCORE.current_score = 0 
	print('RESET SCORE: '.. SCORE.current_score)
end

return SCORE

