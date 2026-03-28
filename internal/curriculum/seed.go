package curriculum

import (
	"fmt"

	"ai-education-platform/internal/db/models"

	"gorm.io/gorm"
)

// ── CBSE generic subjects & chapters ─────────────────────────────────────────

var cbseSubjects = []struct {
	key   string
	title string
}{
	{"math", "Mathematics"},
	{"science", "Science"},
	{"english", "English"},
	{"social", "Social Science"},
}

var cbseChapterDefs = map[string][]struct {
	num   int
	title string
}{
	"math": {
		{1, "Real Numbers"},
		{2, "Polynomials"},
		{3, "Pair of Linear Equations in Two Variables"},
		{4, "Quadratic Equations"},
		{5, "Arithmetic Progressions"},
		{6, "Triangles"},
		{7, "Coordinate Geometry"},
		{8, "Introduction to Trigonometry"},
		{9, "Some Applications of Trigonometry"},
		{10, "Circles"},
		{11, "Areas Related to Circles"},
		{12, "Surface Areas and Volumes"},
		{13, "Statistics"},
		{14, "Probability"},
	},
	"science": {
		{1, "Chemical Reactions and Equations"},
		{2, "Acids, Bases and Salts"},
		{3, "Metals and Non-metals"},
		{4, "Carbon and Its Compounds"},
		{5, "Life Processes"},
		{6, "Control and Coordination"},
		{7, "How do Organisms Reproduce?"},
		{8, "Heredity"},
		{9, "Light — Reflection and Refraction"},
		{10, "The Human Eye and the Colourful World"},
		{11, "Electricity"},
		{12, "Magnetic Effects of Electric Current"},
		{13, "Our Environment"},
	},
	"english": {
		{1, "A Letter to God"},
		{2, "Nelson Mandela — Long Walk to Freedom"},
		{3, "Two Stories about Flying"},
		{4, "From the Diary of Anne Frank"},
		{5, "The Hundred Dresses"},
		{6, "Glimpses of India"},
		{7, "Mijbil the Otter"},
		{8, "Madam Rides the Bus"},
		{9, "The Sermon at Benares"},
		{10, "The Proposal"},
		{11, "Grammar — Tenses and Voice"},
		{12, "Writing Skills — Letters and Essays"},
	},
	"social": {
		{1, "The Rise of Nationalism in Europe"},
		{2, "Nationalism in India"},
		{3, "The Making of a Global World"},
		{4, "The Age of Industrialisation"},
		{5, "Print Culture and the Modern World"},
		{6, "Resources and Development"},
		{7, "Forest and Wildlife Resources"},
		{8, "Water Resources"},
		{9, "Agriculture"},
		{10, "Minerals and Energy Resources"},
		{11, "Manufacturing Industries"},
		{12, "Lifelines of National Economy"},
		{13, "Power Sharing"},
		{14, "Federalism"},
		{15, "Democracy and Diversity"},
		{16, "Political Parties"},
		{17, "Outcomes of Democracy"},
		{18, "Development"},
		{19, "Sectors of the Indian Economy"},
		{20, "Money and Credit"},
		{21, "Globalisation and the Indian Economy"},
		{22, "Consumer Rights"},
	},
}

// questionDefs — MCQ questions reused for CBSE chapters
var questionDefs = map[string][]struct {
	body       string
	options    string
	answer     string
	difficulty string
}{
	"math": {
		{`What is the value of √144?`, `["10","11","12","13"]`, `12`, `easy`},
		{`If 2x + 5 = 15, what is x?`, `["3","4","5","6"]`, `5`, `easy`},
		{`What is the area of a rectangle with length 8 cm and width 5 cm?`, `["30","35","40","45"]`, `40`, `easy`},
		{`Simplify: 3(x + 4) - 2x`, `["x+4","x+12","5x+4","x+8"]`, `x+12`, `medium`},
		{`What is the HCF of 12 and 18?`, `["3","4","6","9"]`, `6`, `easy`},
		{`The sum of angles in a triangle is?`, `["90°","180°","270°","360°"]`, `180°`, `easy`},
		{`What is 15% of 200?`, `["25","30","35","40"]`, `30`, `easy`},
		{`If a = 3 and b = 4, what is a² + b²?`, `["7","12","25","49"]`, `25`, `medium`},
		{`What is the perimeter of a square with side 7 cm?`, `["21","28","35","49"]`, `28`, `easy`},
		{`Solve: 5x - 3 = 2x + 9`, `["2","3","4","5"]`, `4`, `medium`},
	},
	"science": {
		{`What is the chemical formula of water?`, `["H2O","CO2","O2","H2O2"]`, `H2O`, `easy`},
		{`Which organ pumps blood in the human body?`, `["Lungs","Liver","Heart","Kidney"]`, `Heart`, `easy`},
		{`What is the unit of force?`, `["Joule","Watt","Newton","Pascal"]`, `Newton`, `easy`},
		{`Which gas do plants absorb during photosynthesis?`, `["O2","N2","CO2","H2"]`, `CO2`, `easy`},
		{`What is the speed of light approximately?`, `["3×10⁶ m/s","3×10⁸ m/s","3×10¹⁰ m/s","3×10⁴ m/s"]`, `3×10⁸ m/s`, `medium`},
		{`The smallest unit of life is?`, `["Tissue","Organ","Cell","Atom"]`, `Cell`, `easy`},
		{`Which planet is closest to the Sun?`, `["Venus","Earth","Mars","Mercury"]`, `Mercury`, `easy`},
		{`What is the atomic number of Carbon?`, `["4","6","8","12"]`, `6`, `medium`},
		{`Newton's first law is also called?`, `["Law of Acceleration","Law of Inertia","Law of Action","Law of Gravity"]`, `Law of Inertia`, `medium`},
		{`Which vitamin is produced by sunlight?`, `["Vitamin A","Vitamin B","Vitamin C","Vitamin D"]`, `Vitamin D`, `easy`},
	},
	"english": {
		{`Which of these is a noun?`, `["Run","Beautiful","Happiness","Quickly"]`, `Happiness`, `easy`},
		{`Choose the correct past tense of 'go':`, `["Goed","Gone","Went","Goes"]`, `Went`, `easy`},
		{`What is the plural of 'child'?`, `["Childs","Childes","Children","Childrens"]`, `Children`, `easy`},
		{`Which sentence is in passive voice?`, `["She wrote a letter","A letter was written by her","She writes letters","She will write"]`, `A letter was written by her`, `medium`},
		{`The synonym of 'happy' is?`, `["Sad","Joyful","Angry","Tired"]`, `Joyful`, `easy`},
		{`Which punctuation ends a question?`, `[".","!","?",","]`, `?`, `easy`},
		{`'She sings beautifully.' — 'beautifully' is a?`, `["Noun","Verb","Adjective","Adverb"]`, `Adverb`, `medium`},
		{`Choose the correct article: ___ apple a day.`, `["A","An","The","No article"]`, `An`, `easy`},
		{`What is the antonym of 'ancient'?`, `["Old","Modern","Historic","Classic"]`, `Modern`, `easy`},
		{`Identify the conjunction: 'I was tired but I kept working.'`, `["tired","kept","but","working"]`, `but`, `medium`},
	},
	"social": {
		{`Who was the first Prime Minister of India?`, `["Mahatma Gandhi","Sardar Patel","Jawaharlal Nehru","B.R. Ambedkar"]`, `Jawaharlal Nehru`, `easy`},
		{`The Tropic of Cancer passes through which Indian state?`, `["Kerala","Rajasthan","Gujarat","Tamil Nadu"]`, `Gujarat`, `medium`},
		{`What is the capital of India?`, `["Mumbai","Kolkata","New Delhi","Chennai"]`, `New Delhi`, `easy`},
		{`Which river is known as the 'Sorrow of Bihar'?`, `["Ganga","Yamuna","Kosi","Brahmaputra"]`, `Kosi`, `medium`},
		{`The Indian Constitution was adopted on?`, `["15 Aug 1947","26 Jan 1950","26 Nov 1949","2 Oct 1948"]`, `26 Nov 1949`, `medium`},
		{`Which is the largest continent?`, `["Africa","Europe","Asia","Australia"]`, `Asia`, `easy`},
		{`Panchayati Raj is related to?`, `["Central Government","State Government","Local Self Government","Judiciary"]`, `Local Self Government`, `medium`},
		{`The Indus Valley Civilization was discovered in?`, `["1920s","1850s","1900s","1940s"]`, `1920s`, `medium`},
		{`Which ocean is the largest?`, `["Atlantic","Indian","Arctic","Pacific"]`, `Pacific`, `easy`},
		{`The Right to Education Act was passed in?`, `["2005","2009","2012","2015"]`, `2009`, `medium`},
	},
}

// SeedCurriculum seeds both CBSE and TN Matriculation (Samacheer Kalvi) curriculum.
// Safe to call on every startup — uses FirstOrCreate for chapters, count-check for questions.
func SeedCurriculum(db *gorm.DB) error {
	if err := seedCBSE(db); err != nil {
		return err
	}
	if err := seedTNMatriculation(db); err != nil {
		return err
	}
	// Backfill questions for any chapters that have 0 questions (handles re-seeding after schema changes)
	return backfillMissingQuestions(db)
}

// backfillMissingQuestions finds all chapters with no questions and seeds them.
func backfillMissingQuestions(db *gorm.DB) error {
	var chapters []models.Chapter
	if err := db.Find(&chapters).Error; err != nil {
		return fmt.Errorf("backfill: list chapters: %w", err)
	}
	for _, ch := range chapters {
		var count int64
		db.Model(&models.Question{}).Where("chapter_id = ?", ch.ID).Count(&count)
		if count > 0 {
			continue
		}
		// Pick the right question set based on board
		defs := questionDefs
		if ch.Board == "matriculation" {
			if _, ok := tnQuestionDefs[ch.Subject]; ok {
				defs = tnQuestionDefs
			}
		}
		_ = seedQuestionsForChapterWithDefs(db, ch.ID, ch.Subject, defs)
	}
	return nil
}

// seedCBSE seeds generic CBSE chapters for all classes 1–12.
func seedCBSE(db *gorm.DB) error {
	for class := 1; class <= 12; class++ {
		for _, subj := range cbseSubjects {
			for _, ch := range cbseChapterDefs[subj.key] {
				chapterID := fmt.Sprintf("cbse-%d-%s-ch%d", class, subj.key, ch.num)
				title := fmt.Sprintf("Class %d %s: %s", class, subj.title, ch.title)
				chapter := models.Chapter{
					ID: chapterID, Board: "cbse", Class: class,
					Subject: subj.key, Title: title, OrderIndex: ch.num,
				}
				if err := db.FirstOrCreate(&chapter, models.Chapter{ID: chapterID}).Error; err != nil {
					return fmt.Errorf("cbse seed chapter %s: %w", chapterID, err)
				}
				if err := seedQuestionsForChapter(db, chapterID, subj.key); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// seedTNMatriculation seeds TN Samacheer Kalvi chapters for classes 6–12 with real chapter titles.
// Classes 1–5 use generic chapter titles since primary content is foundational.
func seedTNMatriculation(db *gorm.DB) error {
	// Classes 1–5: use generic chapters (same structure as CBSE)
	for class := 1; class <= 5; class++ {
		for _, subj := range cbseSubjects {
			for _, ch := range cbseChapterDefs[subj.key] {
				chapterID := fmt.Sprintf("matriculation-%d-%s-ch%d", class, subj.key, ch.num)
				title := fmt.Sprintf("Class %d %s: %s", class, subj.title, ch.title)
				chapter := models.Chapter{
					ID: chapterID, Board: "matriculation", Class: class,
					Subject: subj.key, Title: title, OrderIndex: ch.num,
				}
				if err := db.FirstOrCreate(&chapter, models.Chapter{ID: chapterID}).Error; err != nil {
					return fmt.Errorf("tn seed chapter %s: %w", chapterID, err)
				}
				if err := seedQuestionsForChapter(db, chapterID, subj.key); err != nil {
					return err
				}
			}
		}
	}

	// Classes 6–12: use real Samacheer Kalvi chapter titles
	for class := 6; class <= 12; class++ {
		classDefs, ok := tnChaptersByClass[class]
		if !ok {
			continue
		}
		for _, subj := range tnSubjects {
			chapters, ok := classDefs[subj.key]
			if !ok {
				continue
			}
			for _, ch := range chapters {
				chapterID := fmt.Sprintf("matriculation-%d-%s-ch%d", class, subj.key, ch.num)
				termLabel := ""
				if ch.term != "annual" {
					termLabel = fmt.Sprintf(" (Term %s)", ch.term)
				}
				title := fmt.Sprintf("Class %d %s: %s%s", class, subj.title, ch.title, termLabel)
				chapter := models.Chapter{
					ID: chapterID, Board: "matriculation", Class: class,
					Subject: subj.key, Title: title, OrderIndex: ch.num,
				}
				if err := db.FirstOrCreate(&chapter, models.Chapter{ID: chapterID}).Error; err != nil {
					return fmt.Errorf("tn seed chapter %s: %w", chapterID, err)
				}
				// Use TN-specific questions if available, else fall back to generic
				qKey := subj.key
				if _, hasTN := tnQuestionDefs[qKey]; !hasTN {
					qKey = subj.key
				}
				if err := seedQuestionsForChapterWithDefs(db, chapterID, qKey, tnQuestionDefs); err != nil {
					// fallback to generic
					_ = seedQuestionsForChapter(db, chapterID, subj.key)
				}
			}
		}
	}
	return nil
}

// seedQuestionsForChapter seeds questions using the generic questionDefs map.
func seedQuestionsForChapter(db *gorm.DB, chapterID, subjectKey string) error {
	return seedQuestionsForChapterWithDefs(db, chapterID, subjectKey, questionDefs)
}

// seedQuestionsForChapterWithDefs seeds questions from a given defs map.
func seedQuestionsForChapterWithDefs(db *gorm.DB, chapterID, subjectKey string, defs map[string][]struct {
	body       string
	options    string
	answer     string
	difficulty string
}) error {
	var count int64
	db.Model(&models.Question{}).Where("chapter_id = ?", chapterID).Count(&count)
	if count > 0 {
		return nil
	}
	qdefs, ok := defs[subjectKey]
	if !ok {
		return nil
	}
	for i, qd := range qdefs {
		q := models.Question{
			ChapterID:  chapterID,
			Type:       "mcq",
			Difficulty: qd.difficulty,
			Body:       qd.body,
			Options:    qd.options,
			Answer:     qd.answer,
		}
		if err := db.Create(&q).Error; err != nil {
			return fmt.Errorf("seed question %d for %s: %w", i, chapterID, err)
		}
	}
	return nil
}
