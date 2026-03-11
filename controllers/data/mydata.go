package mydata

type Component struct {
	ID           string                   `json:"id"`
	Label        string                   `json:"label"`
	Category     string                   `json:"category"`
	Attributes   map[string]string        `json:"attributes"`
	Style        map[string]string        `json:"style"`
	Type         string                   `json:"type"`
	TagName      string                   `json:"tagName"`
	Removable    bool                     `json:"removable"`
	Draggable    string                   `json:"draggable"`
	Copyable     bool                     `json:"copyable"`
	Dropable     bool                     `json:"dropable"`
	Content      string                   `json:"content"`
	Placeholders []string                 `json:"placeholders"`
	Data         []map[string]interface{} `json:"data,omitempty"`
}

var components = []Component{
	{
		ID:       "id0003",
		Label:    "H1-H2-H3-H4-H5",
		Category: "Categoria Texto",
		Attributes: map[string]string{
			"title": "H?",
			"class": "fa fa-header",
		},
		Style: map[string]string{
			"background": "red",
		},
		Type:         "cell",
		TagName:      "td",
		Removable:    true,
		Draggable:    "['tr']",
		Copyable:     true,
		Dropable:     true,
		Content:      "<h1 id='title'>{{title}}</h1> <h2 id='subtitle'>{{subtitle}}</h2> <h3 id='heading'>{{heading}}</h3>",
		Placeholders: []string{"title", "description"},
		Data: []map[string]interface{}{
			{
				"title":     "Item 1 desde el backend",
				"subtitle":  "Subtitle desde el backend .",
				"heading":   29.99,
				"available": true,
			},
			{
				"title":       "Item 2",
				"description": "Description of item 2",
				"price":       19.99,
				"available":   false,
			},
		},
	},
	{
		ID:       "id0004",
		Label:    "Labels",
		Category: "Categoria Texto",
		Attributes: map[string]string{
			"title": "P",
			"class": "fa fa-align-left",
		},
		Style: map[string]string{
			"background": "red",
		},
		Type:         "cell",
		TagName:      "td",
		Removable:    true,
		Draggable:    "['tr']",
		Copyable:     true,
		Dropable:     true,
		Content:      "<p id='text'>{{text}}</p>",
		Placeholders: []string{"text"},
		Data: []map[string]interface{}{
			{
				"text": "Texto de mi backend",
			},
		},
	},
	{
		ID:       "id00005",
		Label:    "Listas ordenadas",
		Category: "Categoria Texto",
		Attributes: map[string]string{
			"title": "Lista Ordenada",
			"class": "fa fa-list-ol",
		},
		Style: map[string]string{
			"background": "blue",
		},
		Type:      "cell",
		TagName:   "td",
		Removable: true,
		Draggable: "['tr']",
		Copyable:  true,
		Dropable:  true,
		Content: `
		<ol>
		  <li id='item1'>{{item1}}</li>
		  <li id='item2'>{{item2}}</li>
		  <li id='item3'>{{item3}}</li>
		</ol>
		`,
		Placeholders: []string{"item1", "item2", "item3"},
		Data: []map[string]interface{}{
			{
				"item1": "Item 01 Diumsa",
				"item2": "Item 02 Diumsa",
				"item3": "Item 03 Diumsa",
			},
		},
	},
	{
		ID:       "id00006",
		Label:    "Listas No ordenadas",
		Category: "Categoria Texto",
		Attributes: map[string]string{
			"title": "Lista No Ordenada",
			"class": "fa fa-list-ul",
		},
		Style: map[string]string{
			"background": "green",
		},
		Type:      "cell",
		TagName:   "td",
		Removable: true,
		Draggable: "['tr']",
		Copyable:  true,
		Dropable:  true,
		Content: `
		  <ul>
			<li>{{itemA}}</li>
			<li>{{itemB}}</li>
			<li>{{itemC}}</li>
		  </ul>
		`,
		Placeholders: []string{"itemA", "itemB", "itemC"},
		Data: []map[string]interface{}{
			{
				"itemA": "Item A Diumsa",
				"itemB": "Item B Diumsa",
				"itemC": "Item C Diumsa",
			},
		},
	},
	{
		ID:       "id00007",
		Label:    "Citas (blockquote)",
		Category: "Categoria Texto",
		Attributes: map[string]string{
			"title": "Citas",
			"class": "fa fa-quote-left",
		},
		Style: map[string]string{
			"background": "yellow",
		},
		Type:      "cell",
		TagName:   "blockquote",
		Removable: true,
		Draggable: "['tr']",
		Copyable:  true,
		Dropable:  true,
		Content: `
		  <blockquote>
			{{quoteText}}
		  </blockquote>
		`,
		Placeholders: []string{"quoteText"},
		Data: []map[string]interface{}{
			{
				"quoteText": "Bloque de Texto",
			},
		},
	},
	{
		ID:       "bar-qr1",
		Label:    "QR Code",
		Category: "Componentes Gráficos",
		Attributes: map[string]string{
			"class": "fa fa-qrcode",
		},
		Style:        map[string]string{},
		Type:         "cell",
		TagName:      "canvas",
		Removable:    true,
		Draggable:    "['div']",
		Copyable:     true,
		Dropable:     true,
		Content:      `<canvas id="qrCodeCanvas"></canvas>`,
		Placeholders: []string{"canvasData"},
		Data: []map[string]interface{}{
			{
				"canvasData": "Datos del canva",
			},
		},
	},
	{
		ID:       "bar-chart",
		Label:    "Gráfico de Barras",
		Category: "Componentes Gráficos",
		Attributes: map[string]string{
			"class": "fa fa-bar-chart",
		},
		Style: map[string]string{
			"background": "orange",
		},
		Type:         "cell",
		TagName:      "canvas",
		Removable:    true,
		Draggable:    "['div']",
		Copyable:     true,
		Dropable:     true,
		Content:      `<canvas id="barChartCanvas"></canvas>`,
		Placeholders: []string{"chartData"},
	},
}
